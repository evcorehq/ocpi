# 0014. A CSMS uses the engine through ocpiapi

- Status: Accepted
- Date: 2026-12-31
- Changed by: [0024](0024-core-is-the-only-entrance.md): the private port is on the
  core

## Context

[ADR 0011](0011-one-repository-installs-the-engine.md) leaves open how a CSMS
creates the first credentials token and gives its own data to the engine. The
contract in `ocpicontract` is between the engine and its modules, so it does not
answer this.

A CSMS needs four things from the engine:

| Need | Example |
| --- | --- |
| Manage connections | Create the first credentials token for a new party |
| Give its own objects | Publish a Location, a Tariff or a CDR |
| Get what other parties sent | Read the Tokens of an eMSP |
| Decide | Accept a StartSession command, or authorize a Token in real time |

`ocppapi` answers the same needs for OCPP. One program, the core, serves it. In
the OCPI engine, each module is a program of its own.

## Options for the address

| | A. A private port of the gateway | B. The core forwards | C. Each program has its own address |
| --- | --- | --- | --- |
| Addresses in the CSMS | One | One | Up to ten |
| New work | A second listener that uses the routes of the module configuration | Routing in the core, which has none | None |
| Risk | The private port must never be public | The core carries all the traffic | The CSMS changes with each module |

## Decision

- **A new repository, `ocpiapi`,** holds the contracts in proto, with REST, as
  `ocppapi` does.
- **One form.** The objects have the form of OCPI 2.3.0, for a party of any
  version. The API also says which version the party uses.
- **One service per owner.** The core serves the connections. Each module serves
  its own objects, and a stream of the changes that other parties made.
- **The CSMS decides.** It serves a Decider, which the modules call for real-time
  authorization, commands and charging profiles. The next table says what the
  module answers when the CSMS does not answer in time.
- **Option A.** The CSMS talks to a second port of the gateway. That port
  accepts only the token of the CSMS, never a credentials token.

| Request from the other party | Answer without the CSMS | Source, OCPI 2.3.0 Edition 2 |
| --- | --- | --- |
| A command | `REJECTED` | Commands, CommandResponseType |
| A charging profile | `REJECTED` | ChargingProfiles, ChargingProfileResponseType |
| Real-time authorization | OCPI status 3000, generic server error | Status codes, 3xxx: Server errors |

No value of AllowedType (Tokens module) says "no answer". Any of them would be
a statement about the Token that the CSMS did not make.

## Consequences

- The API must exist before `ocpi-module-locations`, because Locations is the
  first module with data of the CSMS.
- EVcore imports only `ocpiapi`, and never reads the tables of the engine.
- The module configuration must also name the CSMS interface of each module. This
  is an addition to `ocpicontract`.
