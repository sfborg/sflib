# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.6.4] - 2026-12-15 Tue

- Add: migration of SFGA archives from v0.3.25 (was v0.5.1). Older schemas
  used column names without the `col__` prefix and are still refused,
  because migration would drop their data.
- Fix: enum tables reload failed when Atlas left foreign keys enforcement
  on.

## [v0.6.3] - 2026-12-15 Tue

- Add: SFGA schema v0.5.2 support (sflib now targets SFGA v0.5.2).
- Add: orthographic variant (ORTHOGRAPHIC_VARIANT) nomenclatural status
  in coldp NomStatus enum.
- Add: test that the right SFGA schema is downloaded.
- Fix: migration now reloads enum tables (nom_status, rank, etc.) from the
  target schema.sql, so enum rows added without DDL changes (e.g.
  ORTHOGRAPHIC_VARIANT in SFGA v0.5.2) reach migrated archives. Stale enum
  values are removed.
- Fix: migration rebuilds tables with implicit foreign keys (`REFERENCES
  taxon` without column, used before SFGA v0.5.0) before Atlas inspection,
  because Atlas cannot inspect them.
- Update: modules (Go 1.27.3, atlas v1.4.0, gnlib v0.72.0, etc.).

## [v0.6.2] - 2026-05-14 Thu

- Add: minimal SFGA version as v0.5.1 and removed replace statement for the
  atlas patch that allows implicit references in SQLite schema.

## [v0.6.1] - 2026-05-14 Thu

- Fix: bug in SFGA current version.

## [v0.6.0] - 2026-05-13 Wed

- Add [#27]: use Atlas declarative migration to convert older versions of
  SFGA to the current version. The is a problem with current way how Atlas
  deals with foreign keys because SFGA used implicit references before.
  And replace statements are ignored when a library is used in downstream
  projects. SFGA version starting from v0.5.0 will use explicit foreign
  keys references, but for now we have to make a dependency on our fork
  of atlas. I also added an issue #3728 for Atlas project describing the
  problem.

## [v0.5.11] - 2026-04-02 Thu

- Fix: avoid superfluous, and duplicate synonyms.

## [v0.5.10] - 2026-03-31 Tue

- Fix: CoLDP archives that have references in csv/tsv/psv format as well
  as jsonl, json, or bib formats now get references imported correctly.

## [v0.5.9] - 2026-03-25 Wed

- Add: create value for col__scientific_name from name pieces if sci name is
  empty.

## [v0.5.8] - 2026-03-14 Sat

- Fix: bare names do not get into synonym table.

## [v0.5.7] - 2026-03-13 Fri

- Add: Update nom. status and rank enums.
- Add: Zenodo link, citation.

## [v0.5.6] - 2026-03-05 Thu

- Add: improve documentation, add Zenodo file.

## [v0.5.5] - 2026-02-19 Thu

- Add [#26]: zn-CH becomes chi lang code.

## [v0.5.4] - 2026-02-18 Wed

- Fix: write NameUsage bug.

## [v0.5.3] - 2026-02-07 Sat

- Add [#24]: implement `to text` functionality.

## [v0.5.2] - 2026-02-05 Thu

- Add [#22]: implement `to dwca` functionality.

## [v0.5.1] - 2026-02-03 Tue

- Add [#21]: add `to xsv` functionality.
- Add: improvements in parent/child hierarchy creation;w

## [v0.5.0] - 2026-02-01 Sun

- Add: Close method sets db to nil.
- Add [#20]: flat hierarchy to parent/child.

## [v0.4.9] - 2026-01-20 Tue

- Add: improve xsv import, update modules.

## [v0.4.8] - 2025-12-13 Sat

- Fix: improve basionym inference with OriginalX relationships.
- Add: global basionym inference module.
- Add: persist tw__name_relationship_type in name_relation table.
- Add: TaxonWorks fields for lossless round-tripping.
- Add: local schema path override option (--schema flag).

## [v0.4.7] - 2025-10-24 Fri

- Add: update dependencies and add Justfile.
- Add: update modules.

## [v0.4.6] - 2025-08-27 Wed

- Add: IDs for flat classification files.
- Add: Portugeese nomenclatural statuses.
- Add: update modules.
- Fix [#16]: process synonyms correctly if in DwCA input there are
  acceptedNameUsageID and taxonomicStatus fields together.
- Fix: remove unused error handlings.

## [v0.4.5] - 2025-08-21 Thu

- Add: back `with quotes` option for tsv/pipe files.

## [v0.4.4] - 2025-08-21 Thu

Add: improve nomenclatural status.

## [v0.4.3] - 2025-05-27 Tue

Add: additional converters for nomenclatural status.
Add: vernaculars to coldp.Data.

## [v0.4.2] - 2025-05-21 Wed

Add: read flat classification IDs

## [v0.4.1] - 2025-05-21 Wed

Add: flat classification IDs.

## [v0.4.0] - 2025-05-15 Thu

Add: missing data to SFGA names using parser.

## [v0.3.9] - 2025-05-13 Tue

Add: ability to harvest extensions with multiple files.

## [v0.3.8] - 2025-05-12 Mon

Add [#7]: import DwCA.

## [v0.3.7] - 2025-04-29 Tue

Add: 'department' to actors.

## [v0.3.6] - 2025-04-15 Tue

Add [#13]: update old SFGA to current schema.

## [v0.3.5] - 2025-04-10 Thu

Add: update schema to v0.3.32.

## [v0.3.4] - 2025-04-09 Wed

Add [#12]: writer to CoLDP.
Add [#11]: reader from SFGA.

## [v0.3.3] - 2025-04-06 Sun

Remove: dependency on sqlite3 executable.
Fix: geo-temporal IDs, other small fixes.

## [v0.3.2] - 2025-03-28 Fri

Fix: environment data in coldp.Taxon

## [v0.3.1] - 2025-03-26 Wed

Add [#9]: add XSV to library.

## [v0.3.0] - 2025-03-25 Tue

Add [#8]: add text to library.
Add [#6]: migrate CoLDP to new structure.
Add [#5]: migrate SFGA library to new structure.
Add [#4]: refactor code to accomodate CoLDP and DwCA archives.

## [v0.2.9] - 2025-03-11 Tue

Add: move to coldp v0.3.15: add city, state, country to actor

## [v0.2.8] - 2025-03-10 Mon

Add: add more GN fields to coldp inserts.

## [v0.2.7] - 2025-03-08 Sat

Fix: sfga.Close implementation does not break if sfga database connection
is null.

## [v0.2.6] - 2025-03-05 Wed

Add: move to sfga v0.3.27: name_match table.

## [v0.2.5] - 2025-03-04 Tue

Add: move to sfga v0.3.26: canonical forms in name table.

## [v0.2.4] - 2025-03-01 Sat

Add: move to sfga v0.3.25
Add: tests for coldp insert methods.
Add: update modules.

## [v0.2.3] - 2025-02-20 Thu

Add: coldp insert methods.

## [v0.2.2] - 2025-02-20 Thu

Add: incorporate sfga schema version with the lib.

## [v0.2.1] - 2025-02-20 Thu

Add: improve docs, update modules.

## [v0.2.0] - 2025-02-20 Thu

Add: major refactoring.

## [v0.1.8] - 2025-02-12 Wed

Add: method IsCompatible to check if an app can use the archive.

## [v0.1.7] - 2025-01-23 Thu

Add: fix logs.

## [v0.1.6] - 2025-01-19 Sun

Add: more logs.

## [v0.1.5] - 2024-09-09 Mon

Add [#3]: Improve error handling.

## [v0.1.4] - 2024-09-06 Fri

Add: from-dwca integration.

## [v0.1.3] - 2024-08-24

Add: Decouple database and archive.

## [v0.1.2] - 2024-08-23 Fri

Add [#2]: Connect to SQLite database.

## [v0.1.1] - 2024-08-22 Thu

Add [#1]: Prepare SFGArchive file for use.

## [v0.1.0] - 2024-08-21 Wed

Add: Use cached schema when possible

## [v0.0.1] - 2024-08-20 Tue

Add: Fetching repo works.

## Footnotes

This document follows [changelog guidelines]

[v0.6.4]: https://github.com/sfborg/sflib/compare/v0.6.3...v0.6.4
[v0.6.3]: https://github.com/sfborg/sflib/compare/v0.6.2...v0.6.3
[v0.6.2]: https://github.com/sfborg/sflib/compare/v0.6.1...v0.6.2
[v0.6.1]: https://github.com/sfborg/sflib/compare/v0.6.0...v0.6.1
[v0.6.0]: https://github.com/sfborg/sflib/compare/v0.5.11...v0.6.0
[v0.5.11]: https://github.com/sfborg/sflib/compare/v0.5.10...v0.5.11
[v0.5.10]: https://github.com/sfborg/sflib/compare/v0.5.9...v0.5.10
[v0.5.9]: https://github.com/sfborg/sflib/compare/v0.5.8...v0.5.9
[v0.5.8]: https://github.com/sfborg/sflib/compare/v0.5.7...v0.5.8
[v0.5.7]: https://github.com/sfborg/sflib/compare/v0.5.6...v0.5.7
[v0.5.6]: https://github.com/sfborg/sflib/compare/v0.5.5...v0.5.6
[v0.5.5]: https://github.com/sfborg/sflib/compare/v0.5.4...v0.5.5
[v0.5.4]: https://github.com/sfborg/sflib/compare/v0.5.3...v0.5.4
[v0.5.3]: https://github.com/sfborg/sflib/compare/v0.5.2...v0.5.3
[v0.5.2]: https://github.com/sfborg/sflib/compare/v0.5.1...v0.5.2
[v0.5.1]: https://github.com/sfborg/sflib/compare/v0.5.0...v0.5.1
[v0.5.0]: https://github.com/sfborg/sflib/compare/v0.4.9...v0.5.0
[v0.4.9]: https://github.com/sfborg/sflib/compare/v0.4.8...v0.4.9
[v0.4.8]: https://github.com/sfborg/sflib/compare/v0.4.7...v0.4.8
[v0.4.7]: https://github.com/sfborg/sflib/compare/v0.4.6...v0.4.7
[v0.4.6]: https://github.com/sfborg/sflib/compare/v0.4.5...v0.4.6
[v0.4.5]: https://github.com/sfborg/sflib/compare/v0.4.4...v0.4.5
[v0.4.4]: https://github.com/sfborg/sflib/compare/v0.4.3...v0.4.4
[v0.4.3]: https://github.com/sfborg/sflib/compare/v0.4.2...v0.4.3
[v0.4.2]: https://github.com/sfborg/sflib/compare/v0.4.1...v0.4.2
[v0.4.1]: https://github.com/sfborg/sflib/compare/v0.4.0...v0.4.1
[v0.4.0]: https://github.com/sfborg/sflib/compare/v0.3.9...v0.4.0
[v0.3.9]: https://github.com/sfborg/sflib/compare/v0.3.8...v0.3.9
[v0.3.8]: https://github.com/sfborg/sflib/compare/v0.3.7...v0.3.8
[v0.3.7]: https://github.com/sfborg/sflib/compare/v0.3.6...v0.3.7
[v0.3.6]: https://github.com/sfborg/sflib/compare/v0.3.5...v0.3.6
[v0.3.5]: https://github.com/sfborg/sflib/compare/v0.3.4...v0.3.5
[v0.3.4]: https://github.com/sfborg/sflib/compare/v0.3.3...v0.3.4
[v0.3.3]: https://github.com/sfborg/sflib/compare/v0.3.2...v0.3.3
[v0.3.2]: https://github.com/sfborg/sflib/compare/v0.3.1...v0.3.2
[v0.3.1]: https://github.com/sfborg/sflib/compare/v0.3.0...v0.3.1
[v0.3.0]: https://github.com/sfborg/sflib/compare/v0.2.9...v0.3.0
[v0.2.9]: https://github.com/sfborg/sflib/compare/v0.2.8...v0.2.9
[v0.2.8]: https://github.com/sfborg/sflib/compare/v0.2.7...v0.2.8
[v0.2.7]: https://github.com/sfborg/sflib/compare/v0.2.6...v0.2.7
[v0.2.6]: https://github.com/sfborg/sflib/compare/v0.2.5...v0.2.6
[v0.2.5]: https://github.com/sfborg/sflib/compare/v0.2.4...v0.2.5
[v0.2.4]: https://github.com/sfborg/sflib/compare/v0.2.3...v0.2.4
[v0.2.3]: https://github.com/sfborg/sflib/compare/v0.2.2...v0.2.3
[v0.2.2]: https://github.com/sfborg/sflib/compare/v0.2.1...v0.2.2
[v0.2.1]: https://github.com/sfborg/sflib/compare/v0.2.0...v0.2.1
[v0.2.0]: https://github.com/sfborg/sflib/compare/v0.1.8...v0.2.0
[v0.1.8]: https://github.com/sfborg/sflib/compare/v0.1.7...v0.1.8
[v0.1.7]: https://github.com/sfborg/sflib/compare/v0.1.6...v0.1.7
[v0.1.6]: https://github.com/sfborg/sflib/compare/v0.1.5...v0.1.6
[v0.1.5]: https://github.com/sfborg/sflib/compare/v0.1.4...v0.1.5
[v0.1.4]: https://github.com/sfborg/sflib/compare/v0.1.3...v0.1.4
[v0.1.3]: https://github.com/sfborg/sflib/compare/v0.1.2...v0.1.3
[v0.1.2]: https://github.com/sfborg/sflib/compare/v0.1.1...v0.1.2
[v0.1.1]: https://github.com/sfborg/sflib/compare/v0.1.0...v0.1.1
[v0.1.0]: https://github.com/sfborg/sflib/compare/v0.0.1...v0.1.0
[v0.0.1]: https://github.com/sfborg/sflib/tree/v0.0.1
[#27]: https://github.com/sfborg/sflib/issues/27
[#26]: https://github.com/sfborg/sflib/issues/26
[#24]: https://github.com/sfborg/sflib/issues/24
[#22]: https://github.com/sfborg/sflib/issues/22
[#21]: https://github.com/sfborg/sflib/issues/21
[#20]: https://github.com/sfborg/sflib/issues/20
[#19]: https://github.com/sfborg/sflib/issues/19
[#18]: https://github.com/sfborg/sflib/issues/18
[#17]: https://github.com/sfborg/sflib/issues/17
[#16]: https://github.com/sfborg/sflib/issues/16
[#15]: https://github.com/sfborg/sflib/issues/15
[#14]: https://github.com/sfborg/sflib/issues/14
[#13]: https://github.com/sfborg/sflib/issues/13
[#12]: https://github.com/sfborg/sflib/issues/12
[#11]: https://github.com/sfborg/sflib/issues/11
[#10]: https://github.com/sfborg/sflib/issues/10
[#9]: https://github.com/sfborg/sflib/issues/9
[#8]: https://github.com/sfborg/sflib/issues/8
[#7]: https://github.com/sfborg/sflib/issues/7
[#6]: https://github.com/sfborg/sflib/issues/6
[#5]: https://github.com/sfborg/sflib/issues/5
[#4]: https://github.com/sfborg/sflib/issues/4
[#3]: https://github.com/sfborg/sflib/issues/3
[#2]: https://github.com/sfborg/sflib/issues/2
[#1]: https://github.com/sfborg/sflib/issues/1
[changelog guidelines]: https://keepachangelog.com/en/1.0.0/
