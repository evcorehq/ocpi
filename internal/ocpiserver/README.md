# ocpiserver

```go
import "github.com/evcorehq/ocpi/internal/ocpiserver"
```

Only this module can import this package.

Package ocpiserver serves the Versions and Credentials modules of OCPI 2.3.0 to
other platforms.

Every answer has the response format of OCPI and the message IDs of its request.
An answer never has a routing header, because those "SHALL NOT be used" with
these two modules (OCPI 2.3.0 Edition 2, Transport and format, Message Routing
Headers).

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Credentials` | `Credentials` |  |
| `PublicURL` | `string` | PublicURL is the URL that other platforms use, without a slash at its end. |
| `Modules` | `[]ocpicontract.ModuleInterface` |  |
| `Log` | `*slog.Logger` |  |
| `Now` | `func() time.Time` |  |

## Reference

| Name | What it is |
| --- | --- |
| [`VersionsURL`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/ocpiserver#VersionsURL) | VersionsURL returns the URL of our versions endpoint. |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/ocpiserver#Config) | Config has the parts of a Server. |
| [`Credentials`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/ocpiserver#Credentials) | Credentials answers the Credentials module. |
| [`Server`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/ocpiserver#Server) | Server is the handler for other platforms. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/ocpiserver#New) | New returns a server. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/ocpiserver).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
