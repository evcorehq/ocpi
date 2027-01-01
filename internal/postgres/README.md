# postgres

```go
import "github.com/evcorehq/ocpi/internal/postgres"
```

Only this module can import this package.

Package postgres stores the connections to other platforms in PostgreSQL.

A [Store] has one method for each step of the Credentials module and of the
connections service. Each change locks the row of its connection, so two changes
of one connection never mix. The rules are in docs/data-model.md.

sqlc generates the package gen from the files in queries (docs/adr/0022).

## Reference

| Name | What it is |
| --- | --- |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/postgres#Store) | Store reads and changes the connections. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/postgres#New) | New returns a store on the database, which needs the migrations of the core. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/postgres).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Store]: https://pkg.go.dev/github.com/evcorehq/ocpi/internal/postgres#Store
