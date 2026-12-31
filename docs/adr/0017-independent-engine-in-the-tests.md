# 0017. The end-to-end tests include an independent OCPI implementation

- Status: Proposal
- Date: 2026-12-31
- Adds to: [0009](0009-testing-policy-and-testkit.md)

## Context

The end-to-end tests connect two installs of this engine. Both use the same
libraries, so a wrong reading of the specification passes on both sides.

A web search on 2026-12-31 found no public conformance tool for OCPI. It found
these open implementations. What they support is what their documentation says:

| Implementation | Language | Licence | Versions |
| --- | --- | --- | --- |
| [gocpi](https://github.com/shiv3/gocpi) | Go | MIT | 2.3.0, 2.2.1, 2.1.1 |
| [WWCP_OCPI](https://github.com/OpenChargingCloud/WWCP_OCPI) | Not checked | AGPL-3.0 | 2.3.0, 2.2.1, 2.1.1 |
| [ocpi-python](https://elumobility.github.io/ocpi-python) | Python | Not found | 2.3.0, 2.2.1, 2.1.1 |
| [ocpi-toolkit](https://github.com/IZIVIA/ocpi-toolkit) | Kotlin | MIT | 2.2.1 |

## Decision

- The end-to-end tests also connect one install to `gocpi`, in a small test
  program with a pinned version. It is a dependency of the tests only.
- It starts with the first exchange between two parties, the credentials
  handshake, and not with Locations.
- When the two sides disagree, the text of the specification decides, never the
  other implementation.

## Consequences

- A wrong reading that only this engine has shows up in a test.
- `gocpi` generates most of its code from the OpenAPI specification of OCPI. A
  fault there can fail a test although this engine is right.
- `gocpi` is before v1.0.0, so a new version can break the test program.
- Nobody has run it against this engine yet. The first task is a trial. If it
  fails, `ocpi-python` is next, after a check of its licence.
