# 0010. golang-migrate runs the migrations

- Status: Accepted
- Date: 2026-12-24

## Context

The core and the modules keep their tables in one PostgreSQL database
([ADR 0005](0005-shared-database-owned-tables.md)). Each needs to bring its
schema up to date when it starts, also when several instances start at once.
The standard library has no migration tool. The OCPP engine compared a runner
of its own with golang-migrate and chose golang-migrate (its ADR 0031).

## Decision

[golang-migrate](https://github.com/golang-migrate/migrate) runs the
migrations, as in the OCPP engine.

- The files are plain SQL named `NNNN_name.up.sql`, embedded in the binary
  and run on start.
- Each set of migrations has its own version table, `migration_<name>`,
  because each numbers its files from 1.
- Only `internal/migrate` imports golang-migrate.
- There are no down migrations. A change is undone with a new migration.

## Consequences

- An advisory lock of PostgreSQL lets one instance migrate at a time. The
  others wait, then find nothing to do.
- After a failed migration the program does not start until an operator
  checks the database and sets the version.
- golang-migrate does not notice a gap or a renamed file. The first package
  with migrations (M2) adds a test with the fixed list of its files.
- `internal/migrate` is a copy of the package of the OCPP engine. The modules
  will need it too: M4 decides where it lives then.
