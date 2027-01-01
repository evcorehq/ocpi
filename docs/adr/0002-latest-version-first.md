# 0002. OCPI 2.3.0, 2.2.1 and 2.1.1, latest version first

- Status: Accepted
- Date: 2026-12-20
- Changed by: [0016](0016-never-invent-data.md): a missing field stays missing, without
  a default
- Changed by: [0023](0023-two-ocpi-versions.md): 2.1.1 is dropped
- Completed by: [0015](0015-conversion-in-the-module-library.md): the library of
  each module converts between versions

## Context

Parties run three versions of OCPI: 2.1.1, 2.2.1 and 2.3.0. The engine has to
connect to all of them. The order in which it learns them shapes the data
model. (Decision D1.)

## Decision

The engine supports the three versions. It is built on the latest one first,
and compatibility with older ones is added after it:

1. OCPI 2.3.0 Edition 2 (milestones M2 to M5);
2. OCPI 2.2.1 (M6);
3. OCPI 2.1.1 (M7).

There is one data model, the one of 2.3.0. An older version is translated at
the edge: fields it does not have are left out on the way out, and filled
with defaults on the way in.

## Consequences

- The 2.3.0 libraries (`ocpi230types` and its messages and transport) must
  exist before M2 starts.
- No table and no domain type belongs to one version.
- The data model is checked on paper against the three versions before M2
  writes code, and again at M6 and M7.
- A module that an older version does not have is not listed in its Version
  details.
