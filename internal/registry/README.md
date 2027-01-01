# registry

```go
import "github.com/evcorehq/ocpi/internal/registry"
```

Only this module can import this package.

Package registry has the rules of the connections to other platforms: which
roles and endpoints a connection can have, and which connection belongs to a
party.

It knows no HTTP and no SQL. docs/data-model.md describes the model.

## Reference

| Name | What it is |
| --- | --- |
| [`CheckRoles`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#CheckRoles) | CheckRoles returns an ErrRole for a party whose country code is not two letters, or whose party ID is not three letters or digits. |
| [`Endpoints`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#Endpoints) | Endpoints returns the endpoints to store from the list of a platform. |
| [`Connection`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#Connection) | Connection is the registration with one other platform. |
| [`Choose`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#Choose) | Choose returns the connection for the party, or false when there is none: a direct connection wins over a Hub, then the oldest one wins. |
| [`Registration`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#Registration) | Registration is what a successful POST or PUT of the Credentials module changes at once. |
| [`Status`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#Status) | Status is the state of a connection. |
| [`StatusPending`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#StatusPending) | StatusPending means that the registration is not complete. |
| [`StatusRegistered`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#StatusRegistered) | StatusRegistered means that both platforms can call each other. |
| [`TokenHash`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#TokenHash) | TokenHash is the hash of one of our own tokens. |
| [`ErrUnknown`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#ErrUnknown) | ErrUnknown means that there is no such connection, or that no connection has the token. |
| [`ErrRegistered`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#ErrRegistered) | ErrRegistered means that a platform registers for the second time. |
| [`ErrNotRegistered`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#ErrNotRegistered) | ErrNotRegistered means that the operation needs a registered platform. |
| [`ErrRenewing`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#ErrRenewing) | ErrRenewing means that another renewal of the credentials is running. |
| [`ErrRole`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry#ErrRole) | ErrRole means that a country code or a party ID has a wrong form, or that a party has the same role twice. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/registry).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
