# 0003. Library names use the full version digits

- Status: Accepted
- Date: 2026-12-20
- Changed by: [0013](0013-two-repositories-per-module.md): one messages library
  for each module, not for each version

## Context

The first types library was named `ocpi21types`. "21" does not say whether it
means 2.1 or 2.1.1, and OCPI 2.2 and 2.2.1 would share one name. (Decision
D4.)

## Decision

The name of a library holds every digit of its OCPI version: `ocpi211types`,
`ocpi221types`, `ocpi230types`. The messages and transport libraries follow
the same rule. `ocpi21types` becomes `ocpi211types`.

## Consequences

- The import path says which version a file speaks.
- An edition of the spec, such as 2.3.0 Edition 2, does not change the name.
