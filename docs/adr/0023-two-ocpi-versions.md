# 0023. The engine supports OCPI 2.3.0 and 2.2.1

- Status: Accepted
- Date: 2027-01-01
- Changes: the third version in [0002](0002-latest-version-first.md)
- Supersedes: [0008](0008-map-211-parties-at-the-edge.md)

## Context

[ADR 0002](0002-latest-version-first.md) plans three versions: 2.3.0, 2.2.1 and
2.1.1. The maintainer decided on 2027-01-01 to support no more than two.

2.1.1 is the version that differs most. Its credentials object names one party
and no role, its tokens are not encoded in Base64, and its IDs are
case-sensitive. The [data model check](../data-model.md) found that it needs a
column and rules of its own.

## Decision

The engine supports OCPI 2.3.0 and 2.2.1, in this order. Milestone M7 is
dropped. When the engine gets a newer version, the oldest one leaves.

## Consequences

- A platform that speaks only 2.1.1 cannot connect.
- Each module library reads and writes two versions, not three.
- `ocpi211types` and `ocpi211http` are not needed. They hold no code, so they can
  be archived.
- `ocpi.md` keeps the text of 2.1.1.
