# ocpi

```sh
go install github.com/evcorehq/ocpi/cmd/ocpi@latest
```

Command ocpi is the core program of the evcorehq OCPI engine.

It reads its settings from environment variables (docs/adr/0021 lists them all),
runs the database migrations and opens two addresses:

- OCPI_LISTEN_ADDRESS serves Versions and Credentials to other platforms. A
  proxy with TLS must be in front of it.
- OCPI_API_LISTEN_ADDRESS serves the connections service and the Core API
  (package apiserver). It is private.

It stops on SIGINT or SIGTERM, after the end of the running requests.

"ocpi healthcheck" asks a running core whether it can work, and exits 0 when it
can. A container image without a shell uses it as its health check.

This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
