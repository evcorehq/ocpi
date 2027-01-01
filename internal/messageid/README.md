# messageid

```go
import "github.com/evcorehq/ocpi/internal/messageid"
```

Only this module can import this package.

Package messageid makes the message IDs of OCPI requests.

The spec advises a UUID for X-Request-ID and X-Correlation-ID (OCPI 2.3.0
Edition 2, Transport and format, Unique message IDs).

## Reference

| Name | What it is |
| --- | --- |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/messageid#New) | New returns two new IDs. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/messageid).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
