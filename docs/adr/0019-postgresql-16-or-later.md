# 0019. PostgreSQL 16 or later

- Status: Accepted
- Date: 2027-01-01
- Changes: "PostgreSQL 19" in [0005](0005-shared-database-owned-tables.md),
  [0009](0009-testing-policy-and-testkit.md) and
  [0011](0011-one-repository-installs-the-engine.md)

## Context

The earlier records name PostgreSQL 19. Linux distributions ship older versions:
Ubuntu 24.04 has 16 and Debian 13 has 17. EVcore runs on 16 or later, and both
engines can then share one server.

## Decision

The engine supports PostgreSQL 16 or later. The compose file and all tests use
16, the oldest supported version.

## Consequences

- A test fails when the code needs a later version.
- The code cannot use a feature that came after 16.
