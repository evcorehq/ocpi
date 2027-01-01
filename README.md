# ocpi

[![CI](https://github.com/evcorehq/ocpi/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpi/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpi.svg)](https://pkg.go.dev/github.com/evcorehq/ocpi)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpi?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpi` is the core of the EVCore OCPI engine: Versions, Credentials, the
party registry and the Core API that the modules call. It is the only entrance
for other platforms.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The core knows which parties are connected, which credentials token each one
uses and which modules the engine offers. It serves the two configuration
modules of OCPI, Versions and Credentials, and the Core API of the
[contract](https://github.com/evcorehq/ocpicontract).

The core keeps no state in memory. Everything is in PostgreSQL, so any
number of core instances can run behind one address.

The core speaks OCPI 2.3.0. It does not forward requests to modules yet
([ADR 0024](docs/adr/0024-core-is-the-only-entrance.md)), so platforms can
register with each other, and not more.

| It does | It never does, and where that lives |
| --- | --- |
| Serve the Versions and Credentials modules | Terminate TLS: a proxy or a load balancer in front of the core |
| Hold the parties, their roles, endpoints and tokens | Serve Locations, Sessions, CDRs or another functional module: one repository each, `ocpi-module-<name>` |
| Serve the Core API | Define the Core API: [ocpicontract](https://github.com/evcorehq/ocpicontract) |

`ocpi` is one piece of the EVCore OCPI engine. Every piece can be
used alone, by any project.

## Start the core

You need Docker with Compose. Make the secrets, and keep them: after the loss of
`OCPI_TOKEN_KEY`, every platform has to register again.

```sh
export OCPI_PUBLIC_URL=https://ocpi.example.com
for name in TOKEN_KEY GATEWAY_TOKEN MODULES_TOKEN API_TOKEN; do
  export "OCPI_$name=$(openssl rand -hex 32)"
done
docker compose up --build --wait
```

| Address | For | Serves |
| --- | --- | --- |
| `127.0.0.1:8180` | Other platforms | Versions and Credentials. Put a proxy with TLS in front of it, at `OCPI_PUBLIC_URL` |
| `127.0.0.1:8181` | Your CSMS and the modules | The [connections service](https://github.com/evcorehq/ocpiapi) in REST and gRPC, and the Core API. Keep it private |

Say who you are, and invite another platform:

```sh
curl -X PUT localhost:8181/v1/roles -H "Authorization: Bearer $OCPI_API_TOKEN" \
  -d '{"roles":[{"role":"CPO","countryCode":"NL","partyId":"ABC",
       "businessDetails":{"name":"My company"}}]}'
curl -X POST localhost:8181/v1/connections \
  -H "Authorization: Bearer $OCPI_API_TOKEN" -d '{}'
```

Give the `token` and the `versionsUrl` of the answer to the operator of that
platform. When you get them from another operator, register with them:

```sh
curl -X POST localhost:8181/v1/connections:register \
  -H "Authorization: Bearer $OCPI_API_TOKEN" \
  -d '{"versionsUrl":"https://platform.example/versions","token":"..."}'
```

[ADR 0021](docs/adr/0021-settings-of-the-core.md) lists every setting.

## Requirements

- Go 1.26 or later.
- PostgreSQL 16 or later.
- Docker, to start the core with Compose, and to run the integration and
  end-to-end tests.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| [`github.com/evcorehq/ocpi230http`](https://github.com/evcorehq/ocpi230http) | The HTTP messages, the credentials token and the version details of OCPI 2.3.0 |
| [`github.com/evcorehq/ocpi230types`](https://github.com/evcorehq/ocpi230types) | The types of OCPI 2.3.0 |
| [`github.com/evcorehq/ocpicontract`](https://github.com/evcorehq/ocpicontract) | The module configuration, and the contract of the Core API |
| [`github.com/evcorehq/ocpiapi`](https://github.com/evcorehq/ocpiapi) | The connections service for an operator and a CSMS ([ADR 0014](docs/adr/0014-csms-api.md)) |
| [`google.golang.org/grpc`](https://github.com/grpc/grpc-go), [`google.golang.org/protobuf`](https://github.com/protocolbuffers/protobuf-go), [`github.com/grpc-ecosystem/grpc-gateway/v2`](https://github.com/grpc-ecosystem/grpc-gateway) | Serve the connections service in gRPC and REST |
| [`github.com/jackc/pgx/v5`](https://github.com/jackc/pgx) | PostgreSQL driver, behind `database/sql` |
| [`github.com/golang-migrate/migrate/v4`](https://github.com/golang-migrate/migrate) | Runs the migrations ([ADR 0010](docs/adr/0010-golang-migrate.md)) |
| [`github.com/evcorehq/testkit`](https://github.com/evcorehq/testkit) | Tests only: a PostgreSQL 16 database for each integration test |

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
