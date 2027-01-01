// Package ocpi is the core of the EVCore OCPI engine: Versions,
// Credentials, the party registry and the Core API that the gateway and the
// modules call.
//
// The core knows which parties are connected, which credentials token each one
// uses, and which modules the engine offers. It keeps no state in memory:
// everything is in PostgreSQL 16 or later, so any number of core instances can
// run behind one address.
//
// # Status
//
// This package exports nothing: the core is the program in cmd/ocpi. It speaks
// OCPI 2.3.0, and other platforms can register with it. The gateway and the
// modules are not there yet.
//
// # The other parts of the engine
//
//   - [github.com/evcorehq/ocpicontract] defines the Core API and the
//     headers between the parts. It can be used today.
//   - [github.com/evcorehq/ocpigateway] carries the requests to and from other
//     parties.
//   - [github.com/evcorehq/ocpisdk] helps to write a module in Go.
//   - [github.com/evcorehq/ocpi230types] and
//     [github.com/evcorehq/ocpi230http] are the objects and the HTTP messages
//     of OCPI 2.3.0. Both can be used today, without the engine.
package ocpi
