# 0018. The core calls other platforms in the handshake

- Status: Accepted
- Date: 2027-01-01
- Changes: "the only piece that talks to other parties" in
  [0004](0004-gateway-carries-both-directions.md)
- Changed by: [0024](0024-core-is-the-only-entrance.md): there is no gateway, and
  a module sends its calls through the core

## Context

[ADR 0004](0004-gateway-carries-both-directions.md) gives every call to another
party to the gateway. In the handshake there is no party and no stored endpoint
yet: the core has only a URL and a token. The gateway could not look them up. It
would need a route that sends any token to any URL.

## Decision

The core calls another platform itself, for Versions and Credentials only. This
stays so when the gateway exists. A module still sends every call through the
gateway.

- The URLs must be `https`. The core follows no redirect.
- The other platform chooses the URLs. So the core refuses an address that is
  loopback, private or link-local. It checks the address that it connects to,
  after the DNS lookup.
- `OCPI_ALLOW_PRIVATE_ADDRESSES` allows loopback and private addresses, for tests
  and private networks. A link-local address is always refused, because cloud
  providers serve secrets there.

## Consequences

- No route of the gateway takes a token and a URL from a caller.
- The core needs outgoing network access, and its own time and size limits.
- Two programs, not one, hold the token of another platform in memory.
