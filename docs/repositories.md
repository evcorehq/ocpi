# Repository map

Every repository of the OCPI engine: what it holds, what it depends on and when
it is needed. The reasons are in the decision records
[0007](adr/0007-repositories-and-header-prefix.md),
[0011](adr/0011-one-repository-installs-the-engine.md),
[0012](adr/0012-repository-names-without-hyphens.md) and
[0013](adr/0013-two-repositories-per-module.md).

Since 2026-12-31 all 30 repositories exist. `ocpi230messages` is not one of them:
it ends.

## The layers

A repository depends only on the layers above it.

| Layer | Repositories |
| --- | --- |
| 1. Specification | `ocpi.md` |
| 2. Types, one per version | `ocpi230types`, `ocpi221types`, `ocpi211types` |
| 3. HTTP and JSON that all modules share, one per version | `ocpi230http`, `ocpi221http`, `ocpi211http` |
| 4. Module libraries, one per module: its complete HTTP messages | `ocpilocations`, `ocpitokens` and seven more |
| 5. Contracts | `ocpicontract`, between the engine and its modules; `ocpiapi`, between the engine and a CSMS |
| 6. Help to write a module | `ocpisdk` |
| 7. Programs | `ocpi`, `ocpigateway` and one `ocpi-module-<name>` per module |

The programs do not import each other. They talk through the contracts and the
published views of the database.

## The nine modules

| Module | Library | Program | In OCPI versions |
| --- | --- | --- | --- |
| Locations | `ocpilocations` | `ocpi-module-locations` | 2.3.0, 2.2.1, 2.1.1 |
| Sessions | `ocpisessions` | `ocpi-module-sessions` | 2.3.0, 2.2.1, 2.1.1 |
| CDRs | `ocpicdrs` | `ocpi-module-cdrs` | 2.3.0, 2.2.1, 2.1.1 |
| Tariffs | `ocpitariffs` | `ocpi-module-tariffs` | 2.3.0, 2.2.1, 2.1.1 |
| Tokens | `ocpitokens` | `ocpi-module-tokens` | 2.3.0, 2.2.1, 2.1.1 |
| Commands | `ocpicommands` | `ocpi-module-commands` | 2.3.0, 2.2.1, 2.1.1 |
| Charging Profiles | `ocpichargingprofiles` | `ocpi-module-chargingprofiles` | 2.3.0, 2.2.1 |
| Hub Client Info | `ocpihubclientinfo` | `ocpi-module-hubclientinfo` | 2.3.0, 2.2.1 |
| Invoice Reconciliation | `ocpiinvoicereconciliation` | `ocpi-module-invoicereconciliation` | 2.3.0 |

Versions and Credentials have no repository of their own. The core, `ocpi`,
serves both.

Payments and Bookings are optional modules on separate branches of the
specification. They are not in this map.

## The state of the repositories

| Repository | State | Next |
| --- | --- | --- |
| `ocpi.md` | The text of the three versions | Nothing |
| `ocpi230types`, `ocpi230http` | Complete | Nothing |
| `ocpilocations`, `ocpitokens`, `ocpitariffs`, `ocpisessions`, `ocpicdrs`, `ocpiinvoicereconciliation`, `ocpihubclientinfo` | OCPI 2.3.0 | M6 and M7, for the modules in those versions |
| `ocpicontract` | The contract, version 0 | The additions in [data-model.md](data-model.md) |
| `ocpi` | The core for OCPI 2.3.0: Versions, Credentials, the connections service and the Core API | M6 and M7, for the older versions |
| `ocpiapi` | The connections service | M4 |
| `ocpigateway` | Tooling | M3 |
| `ocpisdk` | Tooling | M4 |
| `ocpi211types` | Empty | M7 |
| `ocpi230messages` | All its code is in the module libraries | The end: no new code |

The other repositories of this page hold only a README.

## The order of the work

| Milestone | Repositories | Result |
| --- | --- | --- |
| M2 | `ocpi`, and the service for connections in `ocpiapi` | Two installs register with each other |
| M3 | `ocpigateway` | One public port for all traffic |
| M4 | The rest of `ocpiapi`, `ocpi-module-locations`, `ocpisdk` | Two installs exchange Locations |
| M5 | `ocpicommands`, `ocpichargingprofiles`, and the programs of the eight other modules | Every module of OCPI 2.3.0 |
| M6 | `ocpi221types`, `ocpi221http`, and each library whose module is in OCPI 2.2.1 | OCPI 2.2.1 |
| M7 | `ocpi211types`, `ocpi211http`, and each library whose module is in OCPI 2.1.1 | OCPI 2.1.1 |
