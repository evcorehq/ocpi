# handshake

```go
import "github.com/evcorehq/ocpi/internal/handshake"
```

Only this module can import this package.

Package handshake registers this platform and another one with each other, with
the Credentials module of OCPI 2.3.0.

A [Receiver] answers the requests of another platform. It calls that platform
while no transaction is open. Then it saves the result in one transaction, which
checks again that the token and the status are still the same. So of two
requests at once, one wins.

## Reference

| Name | What it is |
| --- | --- |
| [`Causes`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#Causes) | Causes returns the cause of each FaultError in err. |
| [`Caller`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#Caller) | Caller is the platform that sent a request. |
| [`FaultError`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#FaultError) | FaultError is an error of our own that comes together with an answer of the other platform, for example of our database. |
| [`Invitation`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#Invitation) | Invitation is what another platform needs to register with us. |
| [`Receiver`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#Receiver) | Receiver answers the Credentials module. |
| [`NewReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#NewReceiver) | NewReceiver returns a receiver. |
| [`ReceiverStore`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#ReceiverStore) | ReceiverStore keeps the connections for a Receiver. |
| [`Sender`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#Sender) | Sender sends the requests of the Credentials module. |
| [`NewSender`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#NewSender) | NewSender returns a sender. |
| [`SenderStore`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#SenderStore) | SenderStore keeps the connections for a Sender. |
| [`ErrCredentials`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#ErrCredentials) | ErrCredentials means that the credentials of the other platform have a value that we don't accept. |
| [`ErrNoRoles`](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#ErrNoRoles) | ErrNoRoles means that nobody set our own roles. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake).
This package is part of [`ocpi`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Receiver]: https://pkg.go.dev/github.com/evcorehq/ocpi/internal/handshake#Receiver
