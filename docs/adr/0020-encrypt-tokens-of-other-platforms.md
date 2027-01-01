# 0020. The tokens of other platforms are encrypted

- Status: Accepted
- Date: 2027-01-01

## Context

The core sends the token of another platform with each call, so it must be able
to read it back ([data-model.md](../data-model.md), P1). The modules share the
database ([ADR 0005](0005-shared-database-owned-tables.md)), and a module must
never see a token ([ADR 0004](0004-gateway-carries-both-directions.md)).

## Decision

The core encrypts these tokens with AES-256-GCM. The key is the setting
`OCPI_TOKEN_KEY`, and it is never in the database.

- Each encrypted token is bound to its connection. It does not open in the row of
  another one.
- Our own tokens stay a SHA-256 hash, because the core only compares them.

## Consequences

- A copy of the database gives no access to other platforms.
- If the key is lost, every platform has to register again.
- There is no change of key yet. It needs a record of its own.
