# coreapi

```go
import "github.com/evcorehq/ocpi/internal/coreapi"
```

Only this module can import this package.

Package coreapi serves the Core API to the gateway and the modules, as the
contract of the evcorehq ocpicontract module describes it.

A caller is known by its bearer token. Every error is a problem document (RFC
9457), and none holds a credentials token.

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Store` | `Store` |  |
| `GatewayToken` | `string` | The bearer tokens of the callers. |
| `ModulesToken` | `string` |  |
| `APIToken` | `string` | APIToken is the token of the CSMS. It opens no operation of this API. |
| `Log` | `*slog.Logger` |  |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/coreapi#Config) | Config has the parts of a Server. |
| [`Server`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/coreapi#Server) | Server is the handler of the Core API. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/coreapi#New) | New returns a server. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/coreapi#Store) | Store finds connections. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/coreapi).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
