# 0005. One database, tables owned by one module, read through views

- Status: Accepted
- Date: 2026-12-20
- Changed by: [0019](0019-postgresql-16-or-later.md): PostgreSQL 16 or later

## Context

Modules need each other's data: Commands reads Sessions, CDRs read Tariffs.
Calling each other for every read would add a network call and a failure to
each one. (Decision E2.)

## Decision

The core and the modules share one PostgreSQL 19 database.

- Each module writes only its own tables.
- A module reads the data of another one through read-only views that the
  owner publishes, never from its tables.
- A change to a published view is a breaking change.

The maintainer confirmed the views on 2026-12-25.

## Consequences

- A module can change its tables as long as its views stay the same.
- A lint rule checks SQL ownership. It starts with the first module that owns
  tables (M4).
- Modules share a database, so they share its limits and its downtime.
