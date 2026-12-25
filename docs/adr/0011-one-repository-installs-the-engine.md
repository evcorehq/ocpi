# 0011. One repository installs the engine: evcorehq/ocpi

- Status: Proposal
- Date: 2026-12-25

## Context

The maintainer wants one repository, `evcorehq/ocpi`, that installs OCPI with
at least the basic modules, as `evcorehq/ocpp` does for OCPP.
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
and the rename costs least before M2 adds code. The parts below that are still
open are marked "Proposal".

### What the repository holds

- The core: everything that `ocpi-core` holds today or gets in M2.
- `compose.yaml`: PostgreSQL 19, the core, the gateway and the basic modules.
  Each piece from another repository is pinned by commit until it has a
  release.
- `modules.conf`: the module configuration that the gateway and the core read,
  in the format of the contract.
- The end-to-end tests of the engine: two installs that talk to each other.

It holds no code of a module or of the gateway. Those stay in
`ocpi-gateway` and `ocpi-module-<name>`, so each one can still be used alone.

### Which modules are basic

Proposal: the basic modules are the ones a CPO and an eMSP need for one
roaming charge, from finding the station to the bill.

| Group | Modules | In the install |
| --- | --- | --- |
| Configuration | Versions, Credentials | Always: the core serves them |
| Basic | Locations, Tokens, Tariffs, Sessions, CDRs, Commands | Started by default |
| Optional | Charging Profiles, Hub Client Info, Invoice Reconciliation | Off by default |

OCPI 2.3.0 requires only Versions and Credentials ("Version information
endpoint"). In its table "Typical OCPI implementations per Role", the six basic
modules are the ones that link a CPO with an eMSP. Charging Profiles links a
CPO with an SCSP, and Hub Client Info needs a Hub. Invoice Reconciliation is
not in the table.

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
- To add an optional module, start its compose profile and add its lines to
  `modules.conf`. To add a module of your own, add its lines with its URL. To
  leave one out, remove both. A module that is not in `modules.conf` is not
  listed in Version details.

### What changes in the milestones

No milestone is added and no order changes.

| Milestone | What it adds to the install |
| --- | --- |
| Before M2 | The rename |
| M2 | `compose.yaml` with PostgreSQL and the core, and the first two-install test |
| M3 | The gateway. It becomes the only public port |
| M4 | Locations: the first install that is useful to a CPO and an eMSP |
| M5 | Tokens, Tariffs, Sessions, CDRs and Commands, each when it passes the conformance kit. Then the optional modules |
| M8 | Published container images, so an install needs no build |

M5 also gets one more exit gate: its full charge flow runs between two default
installs.

## Consequences

- One command installs the engine, and one repository says which versions work
  together.
- `ocpi-core` stops being a name. This record changes that row of ADR 0007;
  the other names stay.
- GitHub redirects the old URL. The Go module path becomes
  `github.com/evcorehq/ocpi`, and the links in the other repositories change,
  one small pull request each.
- A default install runs nine containers: PostgreSQL, the core, the gateway
  and six modules. A small site pays for that in memory. M4 measures it.
- The core can still be used without the modules: its container needs only
  PostgreSQL and the settings.

## Left open

- How a CSMS creates the first credentials token and gives its own data to the
  engine. The contract has no operation for either. The plans of M2 and M4
  must settle it, because an install is not useful without it.
