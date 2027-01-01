# 0021. The settings of the core are a closed list

- Status: Accepted
- Date: 2027-01-01
- Changes: the proposed names in
  [0011](0011-one-repository-installs-the-engine.md)
- Changed by: [0024](0024-core-is-the-only-entrance.md),
  [0025](0025-modules-are-turned-on-through-the-api.md) and
  [0026](0026-one-address-for-each-operator.md), which end three settings

## Context

[ADR 0011](0011-one-repository-installs-the-engine.md) proposes setting names and
leaves them to the plan of the core.

## Decision

The core reads these environment variables and no other. A new one needs a
record.

| Variable | Required | Meaning |
| --- | --- | --- |
| `OCPI_DATABASE_URL` | Yes | PostgreSQL 16 or later |
| `OCPI_PUBLIC_URL` | Yes | The `https` URL that other platforms use, such as `https://ocpi.example.com` |
| `OCPI_TOKEN_KEY` | Yes | 32 bytes in hexadecimal. It encrypts the tokens of other platforms |
| `OCPI_GATEWAY_TOKEN` | Yes | The gateway sends it to the Core API |
| `OCPI_MODULES_TOKEN` | Yes | The modules send it to the Core API |
| `OCPI_API_TOKEN` | Yes | The CSMS sends it to the connections service |
| `OCPI_MODULES_FILE` | No | The module configuration. Empty: no module |
| `OCPI_ALLOW_PRIVATE_ADDRESSES` | No | `true` lets the core call another platform at a private or loopback address. Default `false` |
| `OCPI_LISTEN_ADDRESS` | No | Versions and Credentials. Default `:8180` |
| `OCPI_API_LISTEN_ADDRESS` | No | Core API and connections service. Default `:8181` |
| `OCPI_LOG_LEVEL` | No | `debug`, `info`, `warn` or `error`. Default `info` |

- The three API tokens have at least 32 visible ASCII characters and differ from
  each other. The core does not start otherwise.
- The ports differ from those of the OCPP engine, so both run on one host.

## Consequences

- No setting changes the behaviour of the protocol.
- A wrong setting stops the core at start. The message names the variable, never
  its value.
