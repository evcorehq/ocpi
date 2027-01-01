# 0023. The engine supports OCPI 2.3.0 and 2.2.1

- Status: Accepted
- Date: 2027-01-01
- Changes: the third version in [0002](0002-latest-version-first.md)
- Supersedes: [0008](0008-map-211-parties-at-the-edge.md)

## Context

[ADR 0002](0002-latest-version-first.md) plans three versions: 2.3.0, 2.2.1 and
2.1.1. The maintainer decided on 2027-01-01 to support no more than two.

2.1.1 is the version that differs most (sections of the tag
[`2.1.1-d2`](https://github.com/ocpi/ocpi/tree/2.1.1-d2)):

- Its credentials object names one party and no role (2.1.1, Credentials, 2.1
  "Credentials object").
- It does not ask for tokens in Base64 (2.1.1, Transport and format,
  "Request format").
- Most of its object IDs are of the type `string`, which is case-sensitive
  (2.1.1, Types, 1.5 "string").

The [data model check](../data-model.md) found that it needs a column and rules
of its own.

## Decision

The engine supports OCPI 2.3.0 and 2.2.1, in this order. Milestone M7 is
dropped. When the engine gets a newer version, the oldest one leaves.

## Consequences

- A platform that speaks only 2.1.1 cannot connect.
- Each module library reads and writes two versions, not three. Invoice
  Reconciliation exists only in 2.3.0, so its library has one.
- `ocpi211types` and `ocpi211http` are not needed. They hold no code, so they can
  be archived.
- `ocpi.md` keeps the text of 2.1.1.
