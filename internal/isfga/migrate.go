package isfga

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	atlasschema "ariga.io/atlas/sql/schema"
	atlassqlite "ariga.io/atlas/sql/sqlite"
	"github.com/gnames/gnlib"
	"github.com/sfborg/sflib/config"
	"github.com/sfborg/sflib/pkg/sfga"
)

// Migrate copies the archive to dstDir, applies Atlas schema migration to
// bring it up to the current schema version, updates the version table, and
// returns a new Archive pointing at the migrated copy.
func (a *isfga) Migrate(dstDir string) (sfga.Archive, error) {
	if v := a.Version(); gnlib.CmpVersion(v, config.RepoMinVersion) < 0 {
		return nil, fmt.Errorf("sfga version %s is below minimum supported %s; "+
			"use an older sflib to migrate first", v, config.RepoMinVersion)
	}

	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return nil, fmt.Errorf("creating migration dir: %w", err)
	}

	dstPath := filepath.Join(dstDir, filepath.Base(a.dbPath))
	if err := copyFile(a.dbPath, dstPath); err != nil {
		return nil, fmt.Errorf("copying archive: %w", err)
	}

	ctx := context.Background()

	db, err := sql.Open("sqlite", dstPath)
	if err != nil {
		return nil, fmt.Errorf("opening migrated db: %w", err)
	}
	defer db.Close()

	drv, err := atlassqlite.Open(db)
	if err != nil {
		return nil, fmt.Errorf("opening atlas driver: %w", err)
	}

	var sch sfga.Schema
	if a.cfg.LocalSchemaPath != "" {
		sch = NewSchemaWithLocalPath(a.cfg.GitRepo, a.cfg.LocalSchemaPath)
	} else {
		sch = NewSchema(a.cfg.GitRepo)
	}

	schemaSQL, err := sch.Fetch()
	if err != nil {
		return nil, fmt.Errorf("fetching schema.sql: %w", err)
	}

	seedPath := filepath.Join(dstDir, ".sfga-seed.sqlite")
	defer os.Remove(seedPath)

	desired, err := a.desiredSchemaFromSQL(ctx, schemaSQL, seedPath)
	if err != nil {
		return nil, fmt.Errorf("building desired schema: %w", err)
	}

	// Atlas cannot inspect foreign keys that omit the referenced column
	// (`REFERENCES taxon`), which schemas before v0.5.0 used.
	if err := fixImplicitFKs(ctx, db, seedPath); err != nil {
		return nil, fmt.Errorf("fixing implicit foreign keys: %w", err)
	}

	current, err := drv.InspectSchema(ctx, "main", nil)
	if err != nil {
		return nil, fmt.Errorf("inspecting current schema: %w", err)
	}

	changes, err := drv.SchemaDiff(current, desired)
	if err != nil {
		return nil, fmt.Errorf("computing schema diff: %w", err)
	}

	if len(changes) == 0 {
		slog.Info("SFGA schema is already current, no migration needed")
	} else {
		if err := drv.ApplyChanges(ctx, changes); err != nil {
			return nil, fmt.Errorf("applying schema changes: %w", err)
		}
		slog.Info("SFGA schema migrated", "changes", len(changes))
	}

	// Schema diff covers only DDL. Enum tables (nom_status, rank, etc.)
	// get new rows between versions without any DDL change, so their data
	// has to be reloaded separately.
	if err := reloadEnumData(ctx, db, desired, seedPath); err != nil {
		return nil, fmt.Errorf("reloading enum tables: %w", err)
	}

	if _, err := db.ExecContext(ctx, "DELETE FROM version"); err != nil {
		return nil, fmt.Errorf("clearing version table: %w", err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO version (sf__id) VALUES (?)", config.SchemaVersion); err != nil {
		return nil, fmt.Errorf("setting version: %w", err)
	}

	result := &isfga{cfg: a.cfg}
	result.SetDb(dstPath)
	if _, err := result.Connect(); err != nil {
		return nil, fmt.Errorf("connecting to migrated archive: %w", err)
	}
	return result, nil
}

// desiredSchemaFromSQL builds a SQLite database at seedPath from the provided
// schema SQL and returns the Atlas schema object representing the target
// state. The database at seedPath keeps the enum-table rows of the schema
// and is used later to sync them into the migrated archive.
func (a *isfga) desiredSchemaFromSQL(
	ctx context.Context,
	schemaSQL []byte,
	seedPath string,
) (*atlasschema.Schema, error) {
	if err := os.Remove(seedPath); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("removing stale seed db: %w", err)
	}
	seedDB, err := sql.Open("sqlite", seedPath)
	if err != nil {
		return nil, fmt.Errorf("opening seed db: %w", err)
	}
	defer seedDB.Close()

	if _, err := seedDB.ExecContext(ctx, string(schemaSQL)); err != nil {
		return nil, fmt.Errorf("applying schema.sql: %w", err)
	}

	seedDrv, err := atlassqlite.Open(seedDB)
	if err != nil {
		return nil, fmt.Errorf("opening atlas driver on seed db: %w", err)
	}

	desired, err := seedDrv.InspectSchema(ctx, "main", nil)
	if err != nil {
		return nil, fmt.Errorf("inspecting desired schema: %w", err)
	}
	return desired, nil
}

// reloadEnumData replaces the content of enum tables in the migrated
// archive with the rows from the seed database built from schema.sql. A
// table is treated as an enum table when the seed database has rows in it;
// data tables are empty there and are left untouched. The version table is
// skipped, it is set separately.
//
// SFGA foreign keys have no ON DELETE actions and foreign key enforcement
// is turned off for the connection doing the reload, so clearing enum tables
// does not affect data tables. Enforcement has to be turned off explicitly:
// Atlas turns it on after applying schema changes, and enum tables can
// reference themselves (rank.col__major_rank_id).
func reloadEnumData(
	ctx context.Context,
	db *sql.DB,
	desired *atlasschema.Schema,
	seedPath string,
) error {
	// ATTACH is per-connection, so pin one connection for the whole sync.
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	// The pragma is a no-op inside a transaction, so set it before BEGIN.
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return fmt.Errorf("disabling foreign keys: %w", err)
	}
	if _, err := conn.ExecContext(ctx, "ATTACH DATABASE ? AS seed", seedPath); err != nil {
		return fmt.Errorf("attaching seed db: %w", err)
	}
	defer conn.ExecContext(context.Background(), "DETACH DATABASE seed")

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var tables int
	for _, t := range desired.Tables {
		if t.Name == "version" {
			continue
		}
		tbl := quoteIdent(t.Name)

		var hasRows bool
		q := fmt.Sprintf("SELECT EXISTS (SELECT 1 FROM seed.%s)", tbl)
		if err := tx.QueryRowContext(ctx, q).Scan(&hasRows); err != nil {
			return fmt.Errorf("table %s: %w", t.Name, err)
		}
		if !hasRows {
			continue
		}

		cols := make([]string, len(t.Columns))
		for i, c := range t.Columns {
			cols[i] = quoteIdent(c.Name)
		}
		colList := strings.Join(cols, ", ")

		if _, err := tx.ExecContext(ctx, "DELETE FROM main."+tbl); err != nil {
			return fmt.Errorf("clearing table %s: %w", t.Name, err)
		}
		q = fmt.Sprintf("INSERT INTO main.%s (%s) SELECT %s FROM seed.%s",
			tbl, colList, colList, tbl)
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("filling table %s: %w", t.Name, err)
		}
		tables++
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	slog.Info("SFGA enum tables reloaded", "tables", tables)
	return nil
}

// fixImplicitFKs rebuilds tables that have foreign keys without an explicit
// referenced column (e.g. `REFERENCES taxon`). Such tables are recreated
// from their definition in the seed database (built from schema.sql), and
// the data of columns present in both versions is copied over. Indices
// dropped with the old table are restored later by the Atlas schema diff.
// Tables absent from the seed schema are dropped, as the schema diff would
// drop them anyway.
func fixImplicitFKs(ctx context.Context, db *sql.DB, seedPath string) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	tables, err := queryStrings(ctx, conn, `
SELECT DISTINCT m.name
  FROM sqlite_master m, pragma_foreign_key_list(m.name) p
  WHERE m.type = 'table' AND p."to" IS NULL`)
	if err != nil {
		return fmt.Errorf("finding implicit foreign keys: %w", err)
	}
	if len(tables) == 0 {
		return nil
	}

	// The pragma is a no-op inside a transaction, so set it before BEGIN.
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return fmt.Errorf("disabling foreign keys: %w", err)
	}
	if _, err := conn.ExecContext(ctx, "ATTACH DATABASE ? AS seed", seedPath); err != nil {
		return fmt.Errorf("attaching seed db: %w", err)
	}
	defer conn.ExecContext(context.Background(), "DETACH DATABASE seed")

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, t := range tables {
		if err := rebuildTable(ctx, tx, t); err != nil {
			return fmt.Errorf("table %s: %w", t, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	slog.Info("Rebuilt tables with implicit foreign keys", "tables", tables)
	return nil
}

// rebuildTable replaces table t in main with its seed definition, keeping
// the data of shared columns.
func rebuildTable(ctx context.Context, tx *sql.Tx, t string) error {
	tbl := quoteIdent(t)

	var ddl string
	err := tx.QueryRowContext(ctx,
		"SELECT sql FROM seed.sqlite_master WHERE type = 'table' AND name = ?",
		t,
	).Scan(&ddl)
	if err == sql.ErrNoRows {
		_, err = tx.ExecContext(ctx, "DROP TABLE main."+tbl)
		return err
	}
	if err != nil {
		return fmt.Errorf("reading seed definition: %w", err)
	}

	cols, err := queryStrings(ctx, tx, `
SELECT o.name FROM pragma_table_info(?, 'main') o
  JOIN pragma_table_info(?, 'seed') n ON n.name = o.name`, t, t)
	if err != nil {
		return fmt.Errorf("reading columns: %w", err)
	}

	tmp := quoteIdent(t + "__sflib_old")
	if _, err := tx.ExecContext(ctx,
		fmt.Sprintf("ALTER TABLE main.%s RENAME TO %s", tbl, tmp),
	); err != nil {
		return fmt.Errorf("renaming: %w", err)
	}
	// Seed DDL is "CREATE TABLE name (...)" without schema prefix, so it is
	// created in main.
	if _, err := tx.ExecContext(ctx, ddl); err != nil {
		return fmt.Errorf("creating: %w", err)
	}
	if len(cols) > 0 {
		for i := range cols {
			cols[i] = quoteIdent(cols[i])
		}
		colList := strings.Join(cols, ", ")
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(
			"INSERT INTO main.%s (%s) SELECT %s FROM main.%s",
			tbl, colList, colList, tmp,
		)); err != nil {
			return fmt.Errorf("copying data: %w", err)
		}
	}
	_, err = tx.ExecContext(ctx, "DROP TABLE main."+tmp)
	return err
}

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func queryStrings(
	ctx context.Context,
	q queryer,
	query string,
	args ...any,
) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}

func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
