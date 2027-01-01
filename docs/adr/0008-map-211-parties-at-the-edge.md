# 0008. OCPI 2.1.1 parties are mapped at the edge

- Status: Superseded by [0023](0023-two-ocpi-versions.md)
- Date: 2026-12-20
- Changed by: [0016](0016-never-invent-data.md): a missing field stays missing, without
  a default

## Context

From OCPI 2.2 on, a platform hosts one or more parties, each with a role.
OCPI 2.1.1 has one party per connection, and its credentials name no role.
(Decision E5.)

## Decision

A 2.1.1 party is stored in the same model as any other. The engine maps it
when it connects: its role comes from the credentials exchange, and the
fields that 2.1.1 does not have get defaults.

## Consequences

- The data model stays one model ([ADR 0002](0002-latest-version-first.md)).
- M7 settles how the exchange gives the role, because the 2.1.1 credentials
  object has no field for it.
