# ocpi-core

[![CI](https://github.com/evcorehq/ocpi-core/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpi-core/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpi-core.svg)](https://pkg.go.dev/github.com/evcorehq/ocpi-core)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpi-core?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpi-core` is the core of the EVCore OCPI engine: Versions, Credentials, the
party registry and the Core API that the gateway and the modules call.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The core knows which parties are connected, which credentials token each one
uses and which modules the engine offers. It serves the two configuration
modules of OCPI, Versions and Credentials, and the Core API of the
[contract](https://github.com/evcorehq/ocpi-contract).

The core keeps no state in memory. Everything is in PostgreSQL 19, so any
number of core instances can run behind one address.

The core serves nothing yet: Versions and Credentials come with milestone
M2. Today the repository holds its tooling and the runner of the database
migrations.

| It does | It never does, and where that lives |
| --- | --- |
| Serve the Versions and Credentials modules | Terminate TLS or call another party: [ocpi-gateway](https://github.com/evcorehq/ocpi-gateway) |
| Hold the parties, their roles, endpoints and tokens | Serve Locations, Sessions, CDRs or another functional module: one repository each, `ocpi-module-<name>` |
| Serve the Core API | Define the Core API: [ocpi-contract](https://github.com/evcorehq/ocpi-contract) |

`ocpi-core` is one piece of the EVCore OCPI engine. Every piece can be
used alone, by any project.

## Requirements

- Go 1.26 or later.
- Docker, only to run the integration and end-to-end tests.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| [`github.com/jackc/pgx/v5`](https://github.com/jackc/pgx) | PostgreSQL driver, behind `database/sql` |
| [`github.com/golang-migrate/migrate/v4`](https://github.com/golang-migrate/migrate) | Runs the migrations ([ADR 0010](docs/adr/0010-golang-migrate.md)) |
| [`github.com/evcorehq/testkit`](https://github.com/evcorehq/testkit) | Tests only: a PostgreSQL 19 database for each integration test |

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
