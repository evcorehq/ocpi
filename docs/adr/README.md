# Architecture decision records

Each file records one decision: its context, the decision and its
consequences. Copy [0000-template.md](0000-template.md) to the next free
number, with a short name in lower case and hyphens, for example
`0001-store-port.md`.

A decision is never edited away. To change one, write a new record that
supersedes it, and set the old record's status to "Superseded by NNNN".

| ADR | Title | Status |
| --- | --- | --- |
| [0001](0001-record-architecture-decisions.md) | Record architecture decisions | Accepted |
| [0002](0002-latest-version-first.md) | OCPI 2.3.0, 2.2.1 and 2.1.1, latest version first | Accepted |
| [0003](0003-library-names-use-full-version-digits.md) | Library names use the full version digits | Accepted |
| [0004](0004-gateway-carries-both-directions.md) | The gateway carries the traffic of both directions | Accepted |
| [0005](0005-shared-database-owned-tables.md) | One database, tables owned by one module, read through views | Accepted |
| [0006](0006-own-product.md) | The OCPI engine is its own product | Accepted |
| [0007](0007-repositories-and-header-prefix.md) | Repository names and one header prefix | Accepted |
| [0008](0008-map-211-parties-at-the-edge.md) | OCPI 2.1.1 parties are mapped at the edge | Superseded by 0023 |
| [0009](0009-testing-policy-and-testkit.md) | The testing policy, with the tools of testkit | Accepted |
| [0010](0010-golang-migrate.md) | golang-migrate runs the migrations | Accepted |
| [0011](0011-one-repository-installs-the-engine.md) | One repository installs the engine: evcorehq/ocpi | Accepted |
| [0012](0012-repository-names-without-hyphens.md) | The names of the Go repositories have no hyphens | Accepted |
| [0013](0013-two-repositories-per-module.md) | Two repositories per module: a library and a program | Accepted |
| [0014](0014-csms-api.md) | A CSMS uses the engine through ocpiapi | Accepted |
| [0015](0015-conversion-in-the-module-library.md) | The library of a module converts between versions | Accepted |
| [0016](0016-never-invent-data.md) | A missing field stays missing | Accepted |
| [0017](0017-independent-engine-in-the-tests.md) | The end-to-end tests include an independent OCPI implementation | Accepted |
| [0018](0018-core-calls-platforms-in-the-handshake.md) | The core calls other platforms in the handshake | Accepted |
| [0019](0019-postgresql-16-or-later.md) | PostgreSQL 16 or later | Accepted |
| [0020](0020-encrypt-tokens-of-other-platforms.md) | The tokens of other platforms are encrypted | Accepted |
| [0021](0021-settings-of-the-core.md) | The settings of the core are a closed list | Accepted |
| [0022](0022-sqlc.md) | sqlc generates the Go code of the queries | Accepted |
| [0023](0023-two-ocpi-versions.md) | The engine supports OCPI 2.3.0 and 2.2.1 | Accepted |
| [0024](0024-core-is-the-only-entrance.md) | The core is the only entrance, and carries the traffic of the modules | Accepted |
| [0025](0025-modules-are-turned-on-through-the-api.md) | Modules are turned on through the API of the core | Accepted |
| [0026](0026-one-address-for-each-operator.md) | Each operator has an address of its own | Accepted |
