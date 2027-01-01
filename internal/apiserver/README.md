# apiserver

```go
import "github.com/evcorehq/ocpi/internal/apiserver"
```

Only this module can import this package.

Package apiserver serves the private APIs of the core on one address:

- the connections service of the evcorehq ocpiapi module, in gRPC, and as REST
  under /v1/. It needs the bearer token of the CSMS.
- the Core API for the gateway and the modules, under /v0/. It checks its
  callers itself.
- GET /healthz, without a token: 200 when the core can work.

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Connections` | `connections.ConnectionServiceServer` |  |
| `Token` | `string` | Token is the bearer token of the CSMS. |
| `Core` | `http.Handler` | Core serves the Core API. |
| `Health` | `func(ctx context.Context) error` | Health returns an error while the core can't work. |
| `Log` | `*slog.Logger` |  |

## Reference

| Name | What it is |
| --- | --- |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/apiserver#New) | New returns the handler of the APIs. |
| [`Protocols`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/apiserver#Protocols) | Protocols returns what the server of the APIs must speak: HTTP/1, and HTTP/2 without TLS for gRPC. |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/apiserver#Config) | Config has the parts of the APIs. |
| [`ErrNoToken`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/apiserver#ErrNoToken) | ErrNoToken means that the configuration has no token of the CSMS. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/apiserver).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
