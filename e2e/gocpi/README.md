# The core against gocpi

[gocpi](https://github.com/shiv3/gocpi) is an OCPI library that shares no code
with this engine. These tests let it register with the core, and let the core
register with it.

This folder is a Go module of its own, so that the dependencies of gocpi stay out
of the `go.mod` of the core. `make test-e2e` runs it.

## Differences

The core follows the text of OCPI 2.3.0 Edition 2. gocpi v0.3.0 differs from it
in two places. The test program corrects its answers, because the core refuses
them.

| gocpi v0.3.0 | The spec | In the test |
| --- | --- | --- |
| Its answers have no `X-Correlation-ID` | "every response to this request SHALL contain the same ID" (Transport and format, Unique message IDs) | The filter adds the ID of the request |
| Its timestamps have nanoseconds, up to 30 characters | `DateTime` is a `string(25)` (Types, DateTime) | The filter removes the fraction |

Its package `handshake` chooses only OCPI 2.2.1 as a client. So the test calls
its client directly for 2.3.0.
