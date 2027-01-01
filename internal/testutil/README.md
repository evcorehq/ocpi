# testutil

```go
import "github.com/evcorehq/ocpi/internal/testutil"
```

Only this module can import this package.

Package testutil starts installs of the engine for the end-to-end tests, and
lets them and other platforms call each other over TLS.

## Reference

| Name | What it is |
| --- | --- |
| [`Front`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/testutil#Front) | Front is the public address of a platform. |
| [`Install`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/testutil#Install) | Install is a running install of the engine: its own database and its own core, from the compose.yaml of this repository. |
| [`Sandbox`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/testutil#Sandbox) | Sandbox is a certificate authority, and the platforms that trust it. |
| [`NewSandbox`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/testutil#NewSandbox) | NewSandbox makes a certificate authority for one test. |
| [`HostOne`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/testutil#HostOne) | The names of the platforms. |
| [`HostOther`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/testutil#HostOther) | The names of the platforms. |
| [`HostPeer`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/testutil#HostPeer) | The names of the platforms. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/testutil).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
