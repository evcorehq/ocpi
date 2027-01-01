# 0004. The gateway carries the traffic of both directions

- Status: Accepted
- Date: 2026-12-20
- Changed by: [0018](0018-core-calls-platforms-in-the-handshake.md): the core
  calls other platforms in the handshake
- Changed by: [0024](0024-core-is-the-only-entrance.md): the core does the work of
  the gateway

## Context

OCPI runs in both directions: other parties call the engine, and the engine
calls them. Something must hold the credentials token of the other party for
each outgoing call. (Decision E1.)

## Decision

The gateway is the only piece that talks to other parties, in both
directions.

- Incoming: it checks the credentials token with the core, adds the party
  headers and forwards the request to the module.
- Outgoing: a module sends its request to the gateway and names the target
  party in a header. The gateway gets the token of that party from the core,
  adds it and sends the request.

A module never sees a token.

## Consequences

- TLS, timeouts and connection pools live in one place.
- The Core API needs a token lookup that only the gateway may call.
- A breach of the gateway can expose the token of every party. So the gateway
  asks the core for the token on each call, keeps it in memory only and never
  logs it, and the outgoing path has a test of each refusal.
