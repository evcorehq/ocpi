# settings

```go
import "github.com/evcorehq/ocpi/internal/settings"
```

Only this module can import this package.

Package settings reads the settings of the core program from environment
variables.

The list is closed (docs/adr/0021). No setting changes the behaviour of the
protocol.

## Reference

| Name | What it is |
| --- | --- |
| [`Core`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings#Core) | Core has the settings of the core program. |
| [`Load`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings#Load) | Load reads the settings through lookup, which is os.LookupEnv in the program. |
| [`Secret`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings#Secret) | Secret is a setting that no log and no error may show. |
| [`NewSecret`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings#NewSecret) | NewSecret returns value as a secret. |
| [`DefaultListenAddress`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings#DefaultListenAddress) | The addresses of the two listeners when their settings are empty. |
| [`DefaultAPIListenAddress`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings#DefaultAPIListenAddress) | The addresses of the two listeners when their settings are empty. |
| [`ErrMissing`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings#ErrMissing) | ErrMissing means that a required setting is empty. |
| [`ErrInvalid`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings#ErrInvalid) | ErrInvalid means that the core does not accept the value of a setting. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/settings).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
