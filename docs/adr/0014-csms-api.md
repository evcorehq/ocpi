# 0014. A CSMS uses the engine through ocpiapi

- Status: Proposal
- Date: 2026-12-31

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
  authorization, commands and charging profiles. Without an answer in time, the
  module refuses in the way that the specification gives.
- **Option A.** The CSMS talks to a second port of the gateway. That port
  accepts only the token of the CSMS, never a credentials token.

## Consequences

- The API must exist before `ocpi-module-locations`, because Locations is the
  first module with data of the CSMS.
- EVcore imports only `ocpiapi`, and never reads the tables of the engine.
- The module configuration must also name the CSMS interface of each module. This
  is an addition to `ocpicontract`.
