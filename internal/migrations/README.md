# migrations

```go
import "github.com/evcorehq/ocpi/internal/migrations"
```

Only this module can import this package.

Package migrations holds the SQL migrations of the tables of the core. The core
program runs them on start with [Up].

A file is named NNNN_name.up.sql. Versions start at 0001 and have no gap. A
released file never changes: a change is a new file (docs/adr/0010).

## Reference

| Name | What it is |
| --- | --- |
| [`Up`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/migrations#Up) | Up applies the missing migrations of the core to database. |
| [`Name`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/migrations#Name) | Name identifies the migrations of the core. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/migrations).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Up]: https://pkg.go.dev/github.com/evcorehq/ocpi/internal/migrations#Up
