# 0011. One repository installs the engine: evcorehq/ocpi

- Status: Accepted
- Date: 2026-12-25
- Changed by: [0019](0019-postgresql-16-or-later.md), PostgreSQL 16 or later, and
  [0021](0021-settings-of-the-core.md), the setting names
- Changed by: [0024](0024-core-is-the-only-entrance.md), no gateway, and
  [0025](0025-modules-are-turned-on-through-the-api.md), no `modules.conf`

## Context

The maintainer wants one repository, `evcorehq/ocpi`, that installs OCPI, as
`evcorehq/ocpp` does for OCPP.
[ADR 0007](0007-repositories-and-header-prefix.md) (decision E4) names no such
repository.

`evcorehq/ocpp` does not hold the whole engine. It holds two things:

- the core program, with its settings and migrations;
- `compose.yaml`, which starts the core, the gateway and PostgreSQL. It builds
  the gateway from its own repository, at a pinned commit.

The version engines and the gateway stay in their own repositories. In the
OCPI engine, `ocpi-core` has the place of `evcorehq/ocpp`, without the compose
file.

`ocpi-core` has no release and no command yet, and no other repository imports
it. Three repositories (`ocpi-contract`, `ocpi-gateway`, `ocpi-sdk-go`) and
`ocpi230types` link to it in their files.

## Options

| | A. Rename `ocpi-core` to `ocpi` | B. Add `ocpi` next to `ocpi-core` | C. Move everything into `ocpi` |
| --- | --- | --- | --- |
| What `ocpi` holds | The core and the install | The install only | Core, gateway, contract, SDK and modules |
| Like `evcorehq/ocpp` | Yes | No: OCPP has no install-only repository | No: OCPP keeps its pieces apart |
| Work now | Rename, new module path, new links | A new repository with its tooling | Move four repositories |
| Cost later | A new module version is a pull request in the core's repository | One more repository to keep; a core change needs a second pull request for its pin | A module cannot be released alone |
| Decision E4 | One name changes | One name is added | Replaced |

## Decision

Option A, chosen by the maintainer on 2026-12-25. It is the layout of OCPP,
and the rename costs least before M2 adds code.

### What the repository holds

- The core: everything that `ocpi-core` holds today or gets in M2.
- `compose.yaml`: PostgreSQL 19, the core and the gateway, and one profile for
  each functional module. Each piece from another repository is pinned by
  commit until it has a release.
- `modules.conf`: the module configuration that the gateway and the core read,
  in the format of the contract. By default it names no module.
- The end-to-end tests of the engine: two installs that talk to each other.

It holds no code of a module or of the gateway. Those stay in
`ocpi-gateway` and `ocpi-module-<name>`, so each one can still be used alone.

### Which modules it installs

A default install has only the mandatory modules (chosen by the maintainer on
2026-12-25). In OCPI 2.3.0 these are Versions, "the required base module of
OCPI", and Credentials, the one module that the list of modules does not call
optional ("Version information endpoint"). The core serves both, so a default
install starts no module program.

Every other module is off until the operator enables it:

| Module | Needs, by the spec |
| --- | --- |
| Locations | Tariffs, for the Receiver interface |
| Tokens, Tariffs, Sessions, CDRs, Hub Client Info, Invoice Reconciliation | No dependency named |
| Commands | Locations and Sessions |
| Charging Profiles | Sessions |

### How it installs

```sh
git clone https://github.com/evcorehq/ocpi && cd ocpi
export OCPI_PUBLIC_URL=https://ocpi.example.com
export OCPI_GATEWAY_TOKEN="$(openssl rand -hex 32)"
export OCPI_MODULES_TOKEN="$(openssl rand -hex 32)"
docker compose up --build --detach --wait
```

- The two tokens are those of the Core API (P6 of the
  [contract plan](https://github.com/evcorehq/ocpi-contract/blob/main/docs/plans/m1-module-contract.md)).
  The public URL is needed because Version details lists absolute URLs. The
  setting names are proposals; M2 and M3 settle them.
- `OCPI_DATABASE_URL` replaces the PostgreSQL of the compose file.
- Each program runs its own migrations when it starts, and writes only its own
  tables ([ADR 0005](0005-shared-database-owned-tables.md)).
- To enable a module, start its compose profile and add its lines to
  `modules.conf`. To add a module of your own, add its lines with its URL. A
  module that is not in `modules.conf` is not listed in Version details.

### What changes in the milestones

No milestone is added and no order changes.

| Milestone | What it adds to the install |
| --- | --- |
| Before M2 | The rename |
| M2 | `compose.yaml` with PostgreSQL and the core, and the first two-install test |
| M3 | The gateway. It becomes the only public port |
| M4 | The profile of Locations, the first module that can be enabled |
| M5 | The profiles of the other modules, each when it passes the conformance kit |
| M8 | Published container images, so an install needs no build |

The exit gates of M4 and M5 stay. Their end-to-end tests enable the modules
that they need.

## Consequences

- One command installs the engine, and one repository says which versions work
  together.
- `ocpi-core` stops being a name. This record changes that row of ADR 0007;
  the other names stay.
- GitHub redirects the old URL. The Go module path becomes
  `github.com/evcorehq/ocpi`, and the links in the other repositories change,
  one small pull request each.
- A default install runs three containers: PostgreSQL, the core and the
  gateway. Each enabled module adds one.
- A default install can register with another party, but exchanges no
  Locations, Sessions or CDRs until the operator enables those modules.

## Left open

- How a CSMS creates the first credentials token and gives its own data to the
  engine. The contract has no operation for either. The plans of M2 and M4
  must settle it, because an install is not useful without it.
