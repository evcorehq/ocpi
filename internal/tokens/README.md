# tokens

```go
import "github.com/evcorehq/ocpi/internal/tokens"
```

Only this module can import this package.

Package tokens makes, hashes and encrypts credentials tokens.

The core makes each token that another platform sends to us, and keeps only its
hash. It must send the tokens of other platforms, so it keeps those encrypted
(docs/adr/0020).

## Reference

| Name | What it is |
| --- | --- |
| [`Hash`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/tokens#Hash) | Hash returns the SHA-256 of the token. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/tokens#New) | New makes a token from 32 bytes of random, which is crypto/rand.Reader in the program. |
| [`Sealer`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/tokens#Sealer) | Sealer encrypts the tokens of other platforms with AES-256-GCM. |
| [`NewSealer`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/tokens#NewSealer) | NewSealer returns a sealer with the key. |
| [`KeySize`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/tokens#KeySize) | KeySize is the size of the key of a Sealer, for AES-256. |
| [`ErrSealed`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/tokens#ErrSealed) | ErrSealed is the error of Sealer.Open for a text that the sealer did not make for the connection. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/tokens).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
