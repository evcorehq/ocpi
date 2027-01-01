# connections

```go
import "github.com/evcorehq/ocpi/internal/connections"
```

Only this module can import this package.

Package connections serves the connections service of the evcorehq ocpiapi
module: an operator sets our own roles, and connects us with other platforms.

It maps the messages of the service to the packages handshake and postgres. Only
CreateConnection returns a token.

## Reference

| Name | What it is |
| --- | --- |
| [`PageToken`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/connections#PageToken) | PageToken returns the page token of a position. |
| [`ParsePageToken`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/connections#ParsePageToken) | ParsePageToken returns the position of a page token. |
| [`ParseRoles`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/connections#ParseRoles) | ParseRoles returns the roles of a request. |
| [`Service`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/connections#Service) | Service implements the ConnectionServiceServer of the contract. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/connections#New) | New returns a service. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/connections#Store) | Store keeps our own roles and the connections. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/connections).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
