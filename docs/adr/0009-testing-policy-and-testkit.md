# 0009. The testing policy, with the tools of testkit

- Status: Accepted
- Date: 2026-12-20
- Changed by: [0019](0019-postgresql-16-or-later.md): PostgreSQL 16 or later

## Context

The engine follows the testing policy of EVCore ([testing.md](../testing.md))
from its first commit. The policy needs a check of the test levels, a
coverage check and a PostgreSQL helper. `github.com/evcorehq/testkit` has the
three, and the OCPP engine uses them.

## Decision

Every repository of the engine uses `testkit`:

- `cmd/testlevels` and `cmd/coverfloor`, run by `make` at a pinned commit;
- `testdb`, in the repositories that have a database. It starts PostgreSQL 19
  with testcontainers-go, the one outside test dependency allowed.

The setting that makes a missing Docker fail the tests is
`TESTDB_REQUIRE_DOCKER`, the name that `testkit` reads. It replaces
`OCPI_TESTDB_REQUIRE_DOCKER`, the name in the engine plan.

## Consequences

- The engine has no copy of these tools to maintain.
- A new version of `testkit` reaches each repository through a pull request.
- The two engines share one test dependency
  ([ADR 0006](0006-own-product.md)).
