# 0006. The OCPI engine is its own product

- Status: Accepted
- Date: 2026-12-20

## Context

EVCore also builds an OCPP engine. The two protocols meet in a CSMS, but
neither needs the other. (Decision E3.)

## Decision

The OCPI engine is its own product, in its own repositories, with the same
rules as the OCPP engine. It imports nothing of the OCPP engine.

The test tools of `github.com/evcorehq/testkit` serve every Go repository of
EVCore, so both engines use them
([ADR 0009](0009-testing-policy-and-testkit.md)).

## Consequences

- Each engine is released on its own.
- The tooling of the two engines is copied, not shared. A fix in one is
  brought to the other by hand.
