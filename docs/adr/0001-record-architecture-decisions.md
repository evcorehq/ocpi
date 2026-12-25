# 0001. Record architecture decisions

- Status: Accepted
- Date: 2026-12-20

## Context

The engine is built in several repositories. A decision that lives only in a
plan gets lost, and the next contributor opens it again.

## Decision

Every decision about the engine as a whole gets one record in `docs/adr/` of
this repository. A decision that concerns one repository lives in that
repository.

- The file name is `NNNN-short-title.md`, numbered in order. A number is
  never used twice.
- The status is Proposal, Accepted or Superseded by NNNN.
- A reading that the maintainer has not confirmed is marked "Proposal".
- A record is not rewritten to change a decision. A new record supersedes it.

## Consequences

- A contributor reads the records before changing an area, and cites them in
  pull requests.
- A pull request that adds a record also adds its line to
  [README.md](README.md).
