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

Option A. The library of a module reads, checks and writes the complete requests
and responses of each version, and converts their objects between 2.3.0 and that
version, in both directions. The program only chooses the version and calls the
library.

| Message | Where the program gets the version | What the library does |
| --- | --- | --- |
| Request from another party | The header `Evcore-Ocpi-Version` | Reads and checks it, then converts it to 2.3.0 |
| Our response to it | The same request | Converts the result to that version, then writes the response |
| Request to another party | The Core API | Converts the object to that version, then writes the request |
| Its response to us | The same request | Reads and checks it, then converts it to 2.3.0 |

## Consequences

- `ocpiconvert` is not needed.
- A 2.1.1 CDR contains a Location and Tariffs. So `ocpicdrs` imports
  `ocpilocations` and `ocpitariffs` to convert them. No other library of a
  module needs this today.
- A module in another language must bring its own conversion, or accept only the
  versions that it knows.
- Nothing is built before M6.
