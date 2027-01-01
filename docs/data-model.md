# Data model check: 2.3.0, 2.2.1 and 2.1.1

- Date: 2026-12-26
- Scope: parties, credentials, roles and endpoints, which the core stores (M2)

**Since 2027-01-01** the engine does not support 2.1.1
([ADR 0023](adr/0023-two-ocpi-versions.md)), and each operator gets its own roles
and connections ([ADR 0026](adr/0026-one-address-for-each-operator.md)). The text
below is the check as it was done.

**Result:** one model holds the three versions. No table and no column belongs
to one version only in M2. M6 and M7 each add one column. Two readings are
decided and two are open. The contract needs three additions, the first one in
M3.

[ADR 0002](adr/0002-latest-version-first.md) asks for this check before M2
writes code, and again at M6 and M7.

**Sources:** the specification at the tags
[`v2.3.0-ed2`](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2),
[`v2.2.1-d2`](https://github.com/ocpi/ocpi/tree/v2.2.1-d2) and
[`2.1.1-d2`](https://github.com/ocpi/ocpi/tree/2.1.1-d2).

## The model

A connection is the registration between this engine and one other platform.
Everything else belongs to a connection.

| Table | Key | Other columns |
| --- | --- | --- |
| `connection` | `id`, a UUID that the core makes | `versions_url` and `ocpi_version`, empty only while `PENDING`; `status` (`PENDING`, `REGISTERED`), `hub_country_code`, `hub_party_id`, `created_at` |
| `connection_role` | `connection_id`, `country_code`, `party_id`, `role` | The business details of the role, with its logo |
| `connection_endpoint` | `connection_id`, `identifier`, `role` | `url` |
| `credentials_token` | `id` | `connection_id`, `direction` (`INCOMING`, `OUTGOING`), `state` (`CURRENT`, `PENDING`). `hash` for `INCOMING`, unique; `sealed` for `OUTGOING`; never both (P1). `created_at` |
| `own_role` | `country_code`, `party_id`, `role` | The business details of the role, with its logo |

- A party is a pair of `country_code` and `party_id`. It has no table: it
  exists while a connection has a role for it.
- A party can be on more than one connection (see "One party, two
  connections"). So the pair alone is not a key.
- A module stores the owner of an object as the two values, with no foreign
  key. The object stays when the party unregisters.

## Comparison

| Item | 2.3.0 | 2.2.1 | 2.1.1 | In the model |
| --- | --- | --- | --- | --- |
| Parties of a platform | List of `roles`, one or more | The same | One party, in the credentials object itself | One or more rows of `connection_role` |
| Role of a party | `CPO`, `EMSP`, `NAP`, `NSP`, `OTHER`, `SCSP` | The same, and `HUB` | Not sent | `connection_role.role`, with the values of 2.3.0 (P2, P3) |
| Hub | `hub_party_id`, five characters | A role `HUB` | None | `hub_country_code` and `hub_party_id`, both empty without a Hub |
| Parties behind a Hub | In `roles` | Only in HubClientInfo | None | `connection_role`. Open for 2.2.1, see below |
| Business details | One per role | One per role | One per credentials object | On the role |
| Endpoint | `identifier`, `role`, `url` | The same | `identifier`, `url` | `role` always has a value (P3) |
| Module identifiers | Open list | Closed list, custom values allowed | Closed list, custom values allowed | Text, with no fixed list |
| Credentials token | At most 64 printable ASCII characters | The same | The same | Stored decoded |
| Token in the `Authorization` header | Base64 | Base64 | As it is | Not in the model until M6, see below |
| `country_code`, `party_id` | Case does not matter | Case does not matter | Case matters | Upper case |

The `credentials` endpoint is stored with the role `SENDER`, because the
specification gives its role no meaning.

## How a registration uses it

| Step | Change |
| --- | --- |
| The operator adds a platform that will call us | A `PENDING` connection, with one incoming token (`CREDENTIALS_TOKEN_A`) |
| The operator gives us the token and URL of another platform | A `PENDING` connection, with its `versions_url` and one outgoing token |
| POST or PUT is running | The new token is added as `PENDING`. The other platform already uses it to read our versions, so the core accepts both |
| POST or PUT succeeds | In one transaction: the new tokens become `CURRENT` and all others go; roles and endpoints are replaced; the status is `REGISTERED` |
| POST fails | The `PENDING` connection goes, with its tokens |
| PUT is refused | The new token goes. The old one still works |
| PUT gets no valid answer | The new token stays `PENDING`, because the other platform may use it already. It goes when a later POST or PUT succeeds, in either direction. A later PUT that is refused removes only its own token |
| DELETE | The connection goes, with its roles, endpoints and tokens |

A unique index on `credentials_token` allows one `CURRENT` token per connection
and direction. There can be more than one `PENDING` token, one for each PUT
without a valid answer. It is the form that "one active token per party" of
[testing.md](testing.md) has here, and it owes a concurrent-writer test. A party
on two connections has one current token on each.

## One party, two connections

Two cases put the same party on two connections:

- In 2.3.0, a Hub lists the parties behind it in `roles`. One of them can also
  be connected to us directly.
- In 2.1.1, a company that is CPO and eMSP needs one connection for each role.
  One connection for both came with the `role` field of 2.2.

The Core API asks for a party, or for an endpoint of a party, and expects one
answer. P4 gives the rule.

## Readings

The maintainer confirmed P1 and P4 on 2026-12-26. P2 and P3 are proposals.

| # | Question | Answer | Status | Reason |
| --- | --- | --- | --- | --- |
| P1 | How tokens are stored | Incoming tokens as a SHA-256 hash. Outgoing tokens encrypted ([ADR 0020](adr/0020-encrypt-tokens-of-other-platforms.md)) | Accepted | The core only compares an incoming token, and it makes each one from random bytes, so a plain hash is enough. A copy of the database then gives nobody access to this engine. GET on Credentials returns the token that the caller just sent |
| P2 | The `HUB` role of 2.2.1 | Stored in the two Hub columns, not as a role | Proposal, for M6 | It is the 2.3.0 form, so a Hub is the same in both versions |
| P3 | The role of a 2.1.1 party | The opposite of our own role on that connection. The operator says for each 2.1.1 connection whether we are CPO or eMSP. The role of each endpoint follows from it | Proposal, for M7 | The credentials object has no field for it, and 2.1.1 describes only CPO and eMSP. It answers the question that ADR 0008 leaves to M7 |
| P4 | A party on two connections | A direct connection wins over a Hub. Among equal ones, the first that has the endpoint, oldest first | Accepted | The direct one has fewer steps between the parties |

With P3, the endpoints of a 2.1.1 party get these roles:

| Module | The party is CPO | The party is eMSP |
| --- | --- | --- |
| `locations`, `tariffs`, `sessions`, `cdrs` | `SENDER` | `RECEIVER` |
| `tokens` | `RECEIVER` | `SENDER` |
| `commands` | `RECEIVER` | `SENDER` |

## Additions for older versions

| Milestone | Column | Reason |
| --- | --- | --- |
| M6 | `connection.token_encoding` | The specification says that many 2.1.1 and 2.2 platforms do not encode the token in Base64, and names a configuration flag as one way to handle it |
| M7 | `connection.own_role_id` | A 2.1.1 credentials object holds one party, so the connection must say which of our own roles it shows |

Both have a default for existing rows, and both are valid for any version.

## Additions to the contract

The merged contract has no place for these. Each one can be an optional field,
so it breaks no module.

| Milestone | Addition | Reason |
| --- | --- | --- |
| M3 | The token check takes the `OCPI-from-*` party, and answers with that party only | In 2.3.0 the parties of a Hub are all in `roles`. Without this, each request through a Hub returns the whole list |
| M5 | A way to name a Hub as the caller | A Broadcast Push comes from the Hub itself, and in 2.3.0 a Hub has no role. `Evcore-Party-Role` is required today |
| M6 | The token encoding, in the answer for an endpoint | The gateway writes the `Authorization` header |

## Open for M6: parties behind a 2.2.1 Hub

A 2.2.1 Hub reports only itself in `roles`. The parties behind it come through
HubClientInfo, which is a module, not the core. The core needs them to find
the endpoint of such a party, but a module writes only its own tables
([ADR 0005](adr/0005-shared-database-owned-tables.md)).

Two ways fit the rules: the core reads a view that the module publishes, or the
core serves HubClientInfo itself. The tables above do not change in either
case.

## For the modules, from M4

- A 2.1.1 Location, Tariff, Session, CDR or Token does not name its owner. The
  edge fills `country_code` and `party_id` from the connection, which has one
  party.
- The ID of a Location has at most 39 characters in 2.1.1, and 36 in 2.2.1 and
  2.3.0. The column must hold 39.
- Most object IDs are case-sensitive in 2.1.1, but not in 2.2.1 and 2.3.0. Two
  IDs of a 2.1.1 party that differ only in case would become one object.
