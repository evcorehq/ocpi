# 0007. Repository names and one header prefix

- Status: Accepted
- Date: 2026-12-20
- Changed by: [0012](0012-repository-names-without-hyphens.md), which renames
  three repositories, and [0013](0013-two-repositories-per-module.md), which adds
  a library for each module

## Context

Each piece of the engine must be usable alone, by any project. (Decision E4.)

## Decision

Each piece is one repository:

| Repository | Piece |
| --- | --- |
| `ocpi-contract` | The contract between the engine and its modules, and the conformance kit |
| `ocpi-core` | Versions, Credentials, the party registry and the Core API |
| `ocpi-gateway` | The traffic to and from other parties |
| `ocpi-sdk-go` | Help to write a module in Go |
| `ocpi-module-<name>` | One functional module each, such as `ocpi-module-locations` |

The party headers that the gateway adds share one fixed prefix. The contract
names it (M1).

## Consequences

- `ocpi-sdk-go` leaves room for an SDK in another language.
- The gateway can remove every incoming header with the prefix, so a caller
  cannot pretend to be another party.
