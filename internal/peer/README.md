# peer

```go
import "github.com/evcorehq/ocpi/internal/peer"
```

Only this module can import this package.

Package peer calls the Versions and Credentials modules of another platform.

The other platform chooses each URL that the core calls. So the client accepts
only https, follows no redirect, reads at most 1 MiB, and refuses an address of
our own network (docs/adr/0018).

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `RootCAs` | `*x509.CertPool` | RootCAs are the certificate authorities that the client trusts. Nil means those of the system. |
| `AllowPrivateAddresses` | `bool` | AllowPrivateAddresses lets the client call an address of our own network. |

## Reference

| Name | What it is |
| --- | --- |
| [`CheckAddress`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#CheckAddress) | CheckAddress returns an error if the core must not connect to the address, an IP address with a port. |
| [`CheckURL`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#CheckURL) | CheckURL returns an error if the URL is not https or has no host. |
| [`Client`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#Client) | Client calls other platforms. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#New) | New returns a client. |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#Config) | Config has the settings of a Client. |
| [`Details`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#Details) | Details is what the other platform offers for OCPI 2.3.0. |
| [`RefusedError`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#RefusedError) | RefusedError is a valid answer that reports an error. |
| [`ChangeTimeout`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#ChangeTimeout) | ChangeTimeout is the time for a POST, a PUT or a DELETE. |
| [`ErrNoAnswer`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#ErrNoAnswer) | ErrNoAnswer means that the other platform gave no valid answer. |
| [`ErrRefused`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#ErrRefused) | ErrRefused means that the other platform answered with an error. |
| [`ErrVersion`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#ErrVersion) | ErrVersion means that the other platform does not offer OCPI 2.3.0. |
| [`ErrEndpoints`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer#ErrEndpoints) | ErrEndpoints means that the other platform lists no credentials endpoint. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/peer).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
