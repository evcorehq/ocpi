// Package ocpi is the core of the EVCore OCPI engine: Versions,
// Credentials, the party registry and the Core API that the gateway and the
// modules call.
//
// The core knows which parties are connected, which credentials token each one
// uses, and which modules the engine offers. It keeps no state in memory:
// everything is in PostgreSQL 19 or later, so any number of core instances can
// run behind one address.
//
// # Status
//
// This package exports nothing yet. Versions and Credentials come with
// milestone M2. Today the module holds its tooling and the runner of the
// database migrations.
//
// # The other parts of the engine
//
//   - [github.com/evcorehq/ocpi-contract] defines the Core API and the
//     headers between the parts. It can be used today.
//   - [github.com/evcorehq/ocpi-gateway] carries the requests to and from other
//     parties.
//   - [github.com/evcorehq/ocpi-sdk-go] helps to write a module in Go.
//   - [github.com/evcorehq/ocpi230types] and
//     [github.com/evcorehq/ocpi230http] are the objects and the HTTP messages
//     of OCPI 2.3.0. Both can be used today, without the engine.
package ocpi
