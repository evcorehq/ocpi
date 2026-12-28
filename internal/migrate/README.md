# migrate

```go
import "github.com/evcorehq/ocpi/internal/migrate"
```

Only this module can import this package.

Package migrate runs embedded SQL migrations on PostgreSQL with golang-migrate
(docs/adr/0010).

The core and the modules share one database (docs/adr/0005). Each of them
numbers its own files from 1, so each has its own version table.

## Reference

| Name | What it is |
| --- | --- |
| [`Up`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/migrate#Up) | Up applies the missing migrations at the root of files, in version order. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/migrate).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
