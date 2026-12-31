# 0016. A missing field stays missing

- Status: Proposal
- Date: 2026-12-31
- Changes: "filled with defaults on the way in" in
  [0002](0002-latest-version-first.md), and the defaults in
  [0008](0008-map-211-parties-at-the-edge.md)

## Context

OCPI 2.3.0 requires fields that OCPI 2.1.1 does not have. A default would be a
statement that the other party never made:

| Object | Required in 2.3.0 | In 2.1.1 |
| --- | --- | --- |
| CDR | `cdr_token`, with `uid`, `type` and `contract_id` | Only `auth_id` |
| Location | `time_zone` | Optional |

The specification has the value `#NA` for a required string that cannot be
filled. It is for rare cases, and it does not fit an enumeration such as the
`type` of a token.

A PATCH from a 2.1.1 party changes fields of the 2.1.1 object. It needs that
object, not its conversion.

## Decision

- **Derive only what the specification gives.** The `total_cost` of a 2.1.1 CDR
  excludes VAT, so it becomes the price before taxes.
- **Look up what the engine knows.** The `auth_id` of a 2.1.1 CDR names one of our
  own Tokens. If exactly one Token has it, its `uid` and `type` are known.
- **Leave the rest empty.** The engine stores no value, and the CSMS API lists the
  missing fields of the object.
- **Keep the original.** The engine stores an object from an older version also as
  it arrived, with its version. PATCH applies to the original, and then the
  result is converted.
- **Refuse on the way out.** If an older version cannot express a field that
  changes the meaning of the object, the engine does not send it. It tells the
  CSMS which field it is.

The engine writes no `#NA` of its own.

## Consequences

- A column for a required field of 2.3.0 can be empty when an older version does
  not have the field.
- A CSMS must handle an object with missing fields.
- An original can hold personal data, so it is deleted together with its object.
- M6 and M7 list every such field on paper before they write code, as ADR 0002
  asks.
