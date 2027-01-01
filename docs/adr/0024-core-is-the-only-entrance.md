# 0024. The core is the only entrance, and carries the traffic of the modules

- Status: Accepted
- Date: 2027-01-01
- Changes: the gateway as a program of its own in
  [0004](0004-gateway-carries-both-directions.md), the address of the CSMS in
  [0014](0014-csms-api.md), and the gateway in
  [0011](0011-one-repository-installs-the-engine.md) and
  [0018](0018-core-calls-platforms-in-the-handshake.md)

## Context

[ADR 0004](0004-gateway-carries-both-directions.md) gives the traffic with other
platforms to a gateway, `ocpigateway`. For each request it asks the core who is
calling. The repository holds no code of the gateway yet.

OCPP needs a gateway apart from the core, because a station keeps one connection
open for days. OCPI is plain HTTP requests. A restart of one core instance behind
a load balancer interrupts only the requests that it is handling. The sender can
repeat them, but OCPI does not require it. The result of a command can then get
lost, and its sender waits until the timeout (2.3.0 and 2.2.1, Commands,
"CommandResponse Object"). So an instance that stops waits for its
open requests, up to a time limit.

The maintainer described the engine on 2027-01-01 as an API gateway: the core
manages everything and scales in its own cluster, and each module has a URL and
can scale in a cluster of its own.

## Decision

The core takes the work of the gateway. `ocpigateway` is not built.

- **Incoming:** the core checks the credentials token, adds the party headers and
  forwards the request to the URL of the module.
- **Outgoing:** a module sends its request to the core and names the target party.
  The core adds the token of that party and sends the request.
- **CSMS:** the private port of the gateway becomes a private port of the core.
- A module never sees a credentials token. This rule of ADR 0004 stays.
- The core itself serves Versions and Credentials only. Every other module is
  optional, Locations too. The specification calls only Versions "the required
  base module of OCPI" (2.3.0 and 2.2.1, Versions, introduction), and Credentials
  does the registration.
- The SDK, `ocpisdk`, does the work that all modules share: it reads the party
  headers and calls the core. A module in another language follows the contract.

There are two sizes:

| | Small install | Large install |
| --- | --- | --- |
| Core | One program, with our modules in it | A cluster behind a load balancer |
| Our modules | In the program of the core | One program each, with a cluster of its own |
| Custom modules | One program each | One program each |

Our modules are libraries, so both sizes run the same code.

The engine keeps its own packages, apart from EVcore
([ADR 0006](0006-own-product.md)). Anyone can install it, connect a CSMS of their
own and add modules. EVcore uses the same packages and the same APIs.

## Consequences

- There is one program less, and no network call between the gateway and the core
  for each request.
- The core carries all the traffic. It keeps no state in memory, so more
  instances add capacity.
- A core that is down stops every module for other platforms. A large install runs
  more than one instance.
- A breach of the core exposes the tokens of every platform. With ADR 0004, a
  breach of the gateway did too.
- `OCPI_GATEWAY_TOKEN` and the token lookup of the Core API have no user any more.
  They leave `ocpicontract` and
  [the settings](0021-settings-of-the-core.md).
- The core ends no TLS. A load balancer or a proxy does, as today.
- `ocpigateway` can be archived.
