# 0015. The library of a module converts between versions

- Status: Proposal
- Date: 2026-12-31
- Settles: "at the edge" in [0002](0002-latest-version-first.md)

## Context

[ADR 0002](0002-latest-version-first.md) translates an older version "at the
edge", but names no piece. The gateway cannot do it: it forwards a request and
does not know the objects of a module.

## Options

| | A. The library of each module | B. One library, `ocpiconvert` | C. The gateway |
| --- | --- | --- | --- |
| A new field in Tariffs changes | `ocpitariffs` | `ocpiconvert`, which every module uses | The gateway |
| A module is released alone | Yes | No | No |
| New repositories | None | One | None |

## Decision

Option A. The library of a module converts its objects between 2.3.0 and each
older version, in both directions.

For a request from another party, the program of the module:

1. reads the version in the header `Evcore-Ocpi-Version`;
2. reads and checks the message with the package of that version;
3. converts it to 2.3.0.

For a request to another party, it does the same in the other order. It gets the
version of the party from the Core API.

## Consequences

- `ocpiconvert` is not needed.
- A 2.1.1 CDR contains a Location and Tariffs. So `ocpicdrs` imports
  `ocpilocations` and `ocpitariffs` to convert them. No other library of a
  module needs this today.
- A module in another language must bring its own conversion, or accept only the
  versions that it knows.
- Nothing is built before M6.
