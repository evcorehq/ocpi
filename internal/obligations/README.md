# obligations

```go
import "github.com/evcorehq/ocpi/internal/obligations"
```

Only this module can import this package.

Package obligations is the registry of the tests that the testing policy asks
for by name (docs/testing.md section 8): the concurrent-writer test of each
serialized invariant, and the query-count test of each listing that grows with
party data.

A change that adds an invariant or a listing adds its row to [All]. The test of
this package fails when a recorded test no longer exists.

## Reference

| Name | What it is |
| --- | --- |
| [`Kind`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations#Kind) | Kind is why a test is owed. |
| [`Invariant`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations#Invariant) | Invariant is a rule that must hold with concurrent writers. |
| [`Listing`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations#Listing) | Listing is a list that grows with party data. |
| [`Obligation`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations#Obligation) | Obligation is one test that must exist. |
| [`All`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations#All) | All returns every recorded obligation. |
| [`Missing`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations#Missing) | Missing returns the obligations whose test is not in the integration test files of its folder. |
| [`ErrSource`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations#ErrSource) | ErrSource is returned by Missing when it cannot read a test file. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[All]: https://pkg.go.dev/github.com/evcorehq/ocpi/internal/obligations#All
