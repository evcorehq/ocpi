# 0011. One token protects the Core API

- Status: Accepted
- Date: 2026-12-25

## Context

The gateway and the modules call the Core API. The core must refuse every
other caller. [ADR 0004](0004-gateway-carries-both-directions.md) expects a
token lookup that only the gateway may call, which needs a second secret, one
for the gateway and one for the modules.

## Decision

The Core API has one bearer token. The gateway and every module send the same
value. A request without it gets HTTP 401.

## Consequences

- There is one value to set and to rotate, and a rotation changes the gateway
  and every module.
- The core cannot tell a module from the gateway. This replaces the
  consequence of ADR 0004 that only the gateway may call the token lookup. The
  rest of ADR 0004 stays.
- That a module never reads a credentials token is now a rule for its
  authors, not a check. A breach of any module can expose the token of every
  party.
- Separate tokens can come later without a change to the API: the core would
  accept more than one value.
