# M2 plan: the OCPI core

- Status: Accepted
- Date: 2027-01-01

**Goal:** an install of the core registers with another platform over OCPI
2.3.0, in both directions.

**Exit gate:** two installs register with each other, renew their tokens and
unregister, over HTTPS. Then one install does the same with `gocpi`.

**Approach:** the core is one program with two addresses. One serves Versions
and Credentials to other platforms. The other is private and serves the Core API
and the connections service of `ocpiapi`. All state is in PostgreSQL. Each rule
of the handshake is in one package that knows no HTTP and no SQL.

**Sources:** [data-model.md](../data-model.md), the
[decisions](../adr/README.md), the [module
contract](https://github.com/evcorehq/ocpicontract/blob/main/openapi.json) and
[OCPI 2.3.0 Edition 2](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), chapters
Transport and format, Status codes, Versions and Credentials.

**Not in M2:** the gateway, any module program, OCPI 2.2.1 and 2.1.1.

## Decisions

The maintainer accepted them on 2027-01-01. ADR 0018 to 0022 record C1 to C5.

| # | Question | Answer | Reason |
| --- | --- | --- | --- |
| C1 | Who calls the other platform in the handshake? [ADR 0004](../adr/0004-gateway-carries-both-directions.md) says that only the gateway talks to other parties, and M2 has no gateway | The core does, for Versions and Credentials only, also after M3. Modules still go through the gateway | In the handshake there is no party and no stored endpoint yet, so the gateway could not look them up. It would need a route that sends any token to any URL |
| C2 | Which PostgreSQL? The records say 19 | 16 or later. The compose file and the end-to-end tests use 16 | The maintainer chose 16 for EVcore on 2027-01-01, and both engines can then share a server. The core needs nothing newer. |
| C3 | How are the tokens of other platforms stored? They must be readable ([data-model.md](../data-model.md), P1) | Encrypted with AES-256-GCM. The key is a setting, outside the database | Modules share the database, and a module must never see a token (ADR 0004). A copy of the database then gives nobody access to other platforms |
| C4 | The setting names that [ADR 0011](../adr/0011-one-repository-installs-the-engine.md) leaves open | The closed list in "Settings" | No setting changes the behaviour of the protocol |
| C5 | How is the SQL written? | By hand, and `sqlc` generates the Go code | The OCPP engine does the same. `sqlc` is a build tool, not a dependency |
| C6 | What does the connections service need besides create, list and remove? | Our own roles, register with a platform that gave us a token, and renew the credentials | See "Connections service" |

## Global constraints

- Go 1.26. New outside modules: `google.golang.org/grpc`,
  `google.golang.org/protobuf` and `github.com/grpc-ecosystem/grpc-gateway/v2`,
  for the service in proto with REST ([ADR 0014](../adr/0014-csms-api.md)). Each
  one is in the README and in `depguard`.
- `ocpi230types`, `ocpi230http` and `ocpicontract` give the types, the HTTP
  messages and the module configuration. The core has no copy of a rule that
  they have.
- A token never appears in a URL, a log line or an error text.
- All packages of the core are in `internal/`: no other repository imports them.
- Test levels and coverage floors follow [testing.md](../testing.md).
- A pull request has at most 500 changed lines, without generated code.

## Settings

| Variable | Required | Meaning |
| --- | --- | --- |
| `OCPI_DATABASE_URL` | Yes | PostgreSQL 16 or later |
| `OCPI_PUBLIC_URL` | Yes | The `https` URL that other platforms use, such as `https://ocpi.example.com` |
| `OCPI_TOKEN_KEY` | Yes | 32 bytes in hexadecimal. It encrypts the tokens of other platforms |
| `OCPI_GATEWAY_TOKEN` | Yes | The gateway sends it to the Core API |
| `OCPI_MODULES_TOKEN` | Yes | The modules send it to the Core API |
| `OCPI_API_TOKEN` | Yes | The CSMS sends it to the connections service |
| `OCPI_MODULES_FILE` | No | The module configuration. Empty: no module |
| `OCPI_ALLOW_PRIVATE_ADDRESSES` | No | `true` lets the core call another platform at a private or loopback address. Default `false` |
| `OCPI_LISTEN_ADDRESS` | No | Versions and Credentials. Default `:8180` |
| `OCPI_API_LISTEN_ADDRESS` | No | Core API and connections service. Default `:8181` |
| `OCPI_LOG_LEVEL` | No | `debug`, `info`, `warn` or `error`. Default `info` |

- The three API tokens have at least 32 visible ASCII characters and differ from
  each other. The core does not start otherwise.
- If `OCPI_TOKEN_KEY` is lost, every platform has to register again.
- The ports differ from those of the OCPP engine, so both run on one host.

## OCPI interface

| URL | Serves |
| --- | --- |
| `{public}/ocpi/versions` | Version information |
| `{public}/ocpi/2.3.0` | Version details |
| `{public}/ocpi/2.3.0/credentials` | Credentials |
| `{public}/ocpi/2.3.0/{identifier}/{sender\|receiver}` | A module. The gateway serves it from M3 |

- Version details lists `credentials` with the role `SENDER`, as the spec
  advises, and each line of the module configuration.
- It leaves out a custom module, and the core logs that at start. The spec
  allows a custom module only for a platform "with which there is an agreement".
  M4 or later adds such an agreement to a connection.
- The core always checks the credentials token itself. So the gateway can
  forward these three paths unchanged in M3. `CREDENTIALS_TOKEN_A` names no
  party, so the party headers of the contract cannot carry it.

### Answers

Every answer has the response format of OCPI and the message IDs of its request.

| Request | HTTP | OCPI | Source |
| --- | --- | --- | --- |
| No token, or an unknown one | 401 | 2000 | Authorization header |
| The body is not JSON | 400 | 2000 | Status codes |
| A message ID is missing, or the Credentials object is not valid | 200 | 2001 | Unique message IDs; Status codes |
| POST from a platform that is registered | 405 | 2000 | POST method |
| PUT or DELETE from a platform that is not registered | 405 | 2000 | PUT and DELETE methods |
| PATCH | 405 | 2000 | Interfaces and endpoints |
| The versions or the details of the other platform cannot be read | 200 | 3001 | Errors during registration |
| The other platform does not offer 2.3.0 | 200 | 3002 | 3xxx: Server errors |
| The other platform lists no `credentials` endpoint | 200 | 3003 | Required endpoints not available |
| The core has a fault, after the token check | 200 | 3000 | Status codes: no HTTP error for a request that reached the OCPI layer |
| The core cannot check the token | 500 | 3000 | The same: the sender is not authenticated |
| POST succeeds | 201 | 1000 | Status codes: a new object |
| GET, PUT or DELETE succeeds | 200 | 1000 | Status codes |

- A missing message ID gets a new UUID in the answer, because the answer must
  have one.
- A platform without a module in common is accepted: a default install has none.
- The `url` of the other platform, and each URL that it lists, must be `https`.
  The spec protects the interfaces "with SSL". An `http` URL gives 2001 in the
  Credentials object and 3001 in a list.

## The handshake

Another platform registers with us (we are the Receiver):

1. Find the connection by the hash of the token.
2. Read the versions and the details of the other platform with its new token.
   No transaction is open during these calls.
3. In one transaction, lock the connection and check that the token and the
   status are still the same. Then replace tokens, roles and endpoints.
4. Answer with a new token.

Two requests at once cannot both win step 3. The second POST gets 405, and the
second PUT gets 401, because its token is no longer valid.

We register with another platform (we are the Sender):

1. Read its versions and details with the token that the operator got.
2. Save a `PENDING` connection with our new token. The other platform uses it
   before it answers, and any instance of the core can get that request.
3. Send POST. On success, save the answer in one transaction.

| Failure | Result |
| --- | --- |
| POST is refused | The connection goes. The operator tries again |
| POST gets no valid answer | The connection goes too, but the other platform may have registered us. Then our `CREDENTIALS_TOKEN_A` is no longer valid. `Register` reports that its operator must check, remove the connection and give a new token |
| The core stops during a POST | The `PENDING` connection stays in the list. The operator deletes it |
| PUT is refused | The new token goes. The old one still works |
| PUT gets no valid answer | The new token stays `PENDING`, because the other platform may use it already. It goes when a later renewal succeeds, in either direction |
| The core stops during a PUT | The same |

When a PUT gets no valid answer, the other platform can have our new token while
we do not have its new one. Then our calls to it get 401 until it renews too, or
both sides register again. `UpdateCredentials` reports this.

Keeping that token changes [data-model.md](../data-model.md), where it goes in
every case. A connection can have more than one `PENDING` token, and a refused
PUT removes only its own.

One PUT at a time runs for a connection:

- It starts in a transaction that locks the row of the connection and saves the
  new token. It is refused when the newest `PENDING` token is younger than 2
  minutes.
- The 60 seconds of its deadline start when the token is saved. A core that was
  paused does not send the PUT after that.
- It ends in a transaction that locks the same row. When its token is gone,
  another POST or PUT succeeded first. Then nothing is saved, and
  `UpdateCredentials` reports the same as for a PUT without a valid answer.

The other platform chooses the URLs that we call. So the core refuses an address
that is loopback, private or link-local, unless `OCPI_ALLOW_PRIVATE_ADDRESSES`
is `true`. It checks the address that it connects to, after the DNS lookup. A
link-local address is always refused, because cloud providers serve secrets
there.

Fixed limits for calls to another platform: 10 seconds for a GET, 60 seconds for
a POST, PUT or DELETE, 1 MiB for an answer, and no redirect. The other platform
has to call us back before it answers a POST, so that one needs more time.

## Tables

The tables of [data-model.md](../data-model.md), with these details:

| Table | Addition |
| --- | --- |
| `connection` | `id` is a UUID that the core makes. `created_at` gives the order of P4 in data-model.md. `versions_url` and `ocpi_version` are empty only while `PENDING` |
| `credentials_token` | `hash` for `INCOMING`, `sealed` for `OUTGOING`, never both. `created_at`. The hash is unique |
| `connection_role`, `own_role` | The fields of BusinessDetails as columns, with those of its logo |

## Core API

The three operations of the contract, without a change.

- A token check of a `PENDING` connection answers `registered: false`, no
  parties and `ocpi_version: 2.3.0`. The contract requires a version, and no
  other one exists before M6.
- A party on two connections follows P4 of data-model.md: a direct connection
  before a Hub, then the oldest.

## Connections service

The package `connections` of `ocpiapi`, in proto and REST:

| Operation | REST | What it does |
| --- | --- | --- |
| `SetRoles` | `PUT /v1/roles` | Replaces our own roles. At least one |
| `GetRoles` | `GET /v1/roles` | Returns them |
| `CreateConnection` | `POST /v1/connections` | Returns a new `CREDENTIALS_TOKEN_A` and our versions URL, to give to the other platform. The token is never shown again |
| `Register` | `POST /v1/connections:register` | Takes the versions URL and the token of the other platform, and registers |
| `UpdateCredentials` | `POST /v1/connections/{id}:updateCredentials` | Sends PUT: a new token, our present roles and endpoints |
| `GetConnection`, `ListConnections` | `GET /v1/connections/{id}`, `GET /v1/connections` | Status, version, roles and endpoints, never a token. The list has pages |
| `DeleteConnection` | `DELETE /v1/connections/{id}` | Sends DELETE to a registered platform, then removes the connection. It also removes it when that platform does not answer, and says so |

Why the three additions of C6:

- **Roles.** A Credentials object needs at least one role, so no handshake works
  without them.
- **Register.** "All implementations need to be able call this module on any
  other platform" (Interfaces and endpoints).
- **Renew.** A platform that suspects a token "SHALL initiate a credentials
  token update as soon as possible" (Updating the credentials).

| gRPC status | When |
| --- | --- |
| `INVALID_ARGUMENT` | A field is wrong, also an `http` URL |
| `NOT_FOUND` | No such connection |
| `FAILED_PRECONDITION` | No own roles yet, not registered, or a renewal is running |
| `UNAVAILABLE` | The other platform gave no valid answer. The text says which request failed |
| `ABORTED` | The other platform refused. The text has its HTTP and OCPI status codes |

The OpenAPI document, the MCP tools and the website of `ocpiapi` come with M4.

## Trial of gocpi

A first trial on 2027-01-01 ran `gocpi` v0.3.0 against `ocpi230http` v0.5.0,
without the core.

| Direction | Result |
| --- | --- |
| Its client sends Credentials to our library | Passes: token, message IDs, body and answer |
| Our library reads the answers of its server | Refused, for two faults in the answers |

- Its server sends no `X-Correlation-ID`. The spec: "every response to this
  request SHALL contain the same ID" (Unique message IDs).
- Its timestamps have up to 30 characters, with nanoseconds. DateTime is a
  `string(25)` (Types).
- Its package `handshake` chooses only 2.2.1. For 2.3.0 the test program calls
  its client directly.

So the result is usable, with a small filter in the test program that corrects
these two faults. The core stays strict. A report to the `gocpi` project is a
separate step that the maintainer decides.

The test program is a Go module of its own, so the dependencies of `gocpi` do
not reach the `go.mod` of the core.

## Inputs that need a test

1. Two POST requests with the same `CREDENTIALS_TOKEN_A` at once: one wins (task
   3 and task 6).
2. The request of the other platform, during our POST, reaches another instance
   of the core (task 7).
3. The answer to our PUT is lost (task 7).
4. The other platform never answers, redirects, or sends HTML or a body without
   end (task 5).
5. A role with `nl` and `tnm` is stored and found as `NL` and `TNM` (task 3).

## Tasks

Each task is one or more pull requests. Write the test first, watch it fail,
then write the code. Each one ends with `make check`, a line in `CHANGELOG.md`
and the docs it changes.

### Task 1: record the decisions

**Files:** `docs/adr/0018` to `0022`, `docs/data-model.md`, `docs/testing.md`,
`AGENTS.md`

- [ ] One record for each of C1 to C5. ADR 0004, 0005, 0010 and 0011 get a
  "Changed by" line.
- [ ] `data-model.md` gets the additions of "Tables" and the changed row of "PUT
  gets no valid answer". `AGENTS.md` says that the core calls other platforms
  for Versions and Credentials.
- [ ] Run `make lint-md`. Expected: pass.

### Task 2: the connections service, in ocpiapi

**Files:** the tooling of an OCPI repository with the proto targets of
`ocppapi`; `proto/ocpiapi/connections/v1/connections.proto`, `proto/http.yaml`,
`connections/`

**Produces:** the Go package `github.com/evcorehq/ocpiapi/connections`, with the
eight operations above, and release v0.1.0.

- [ ] `TestService_Operations`: the service has exactly the eight operations,
  and each one has the REST path of the table.
- [ ] `TestTokens_AreRedacted`: every field named `token` has `debug_redact`.
- [ ] Write the proto. Run `make proto proto-check check`. Expected: pass.

### Task 3: parties and tables

**Files:** `internal/registry/`, `internal/migrations/0001_connection.up.sql`,
`internal/postgres/`, `sqlc.yaml`, `internal/obligations/obligations.go`

**Produces:**

```go
package registry

type Connection struct {
    ID          string
    Status      Status // PENDING or REGISTERED
    VersionsURL string
    OcpiVersion string
    Hub         *ocpi230http.Party
    Roles       []ocpi230http.CredentialsRole
    Endpoints   []ocpi230http.Endpoint
    CreatedAt   time.Time
}

// Registration is what a successful POST or PUT changes at once.
type Registration struct {
    ConnectionID string
    Used         [32]byte // the hash of the token that the request had
    Platform     ocpi230http.Credentials // Token is the new outgoing token
    Endpoints    []ocpi230http.Endpoint
    Incoming     [32]byte // the hash of the new incoming token
}

var (
    ErrUnknown       = errors.New("unknown connection or token")
    ErrRegistered    = errors.New("the platform is already registered")
    ErrNotRegistered = errors.New("the platform is not registered")
    ErrRenewing      = errors.New("a renewal is running")
)

func Choose(candidates []Connection, party ocpi230http.Party) (Connection, bool)
```

- [ ] `TestChoose`, a table: a direct connection wins over an older Hub; the
  older of two direct ones wins; a `PENDING` one never wins.
- [ ] `TestMigrations_FixedList`: the names of the migration files are exactly
  the list in the test (ADR 0010).
- [ ] `TestRegister_OneWinner`: 8 goroutines save a registration for one
  `CREDENTIALS_TOKEN_A`. One succeeds, 7 get `ErrRegistered`, and the connection
  has one current token in each direction. Record it in the obligations.
- [ ] `TestRegister_KeepsOtherConnections`: a second connection with the same
  party keeps its rows.
- [ ] `TestListConnections_Statements`: a page of 50 connections costs as many
  statements as a page of 1. Record it in the obligations.
- [ ] `TestFindParty_IgnoresCase`: a role saved as `nl`, `tnm` is stored and
  found as `NL`, `TNM`.
- [ ] Write the code. Run `make check`. Expected: pass.

### Task 4: settings and token encryption

**Files:** `internal/settings/`, `internal/tokens/`

**Produces:**

```go
func Load(lookup func(string) (string, bool)) (Core, error) // package settings

// Package tokens.
func New(random io.Reader) (ocpi230http.CredentialsToken, error)
func Hash(token ocpi230http.CredentialsToken) [32]byte
func NewSealer(key [32]byte) (Sealer, error)
func (s Sealer) Seal(connectionID string, token ocpi230http.CredentialsToken) ([]byte, error)
func (s Sealer) Open(connectionID string, sealed []byte) (ocpi230http.CredentialsToken, error)
```

- [ ] `TestLoad_Refuses`, a table: each required setting empty; an `http` public
  URL, and one with a query; a key of 31 bytes; a token of 31 characters; two
  equal tokens. The error names the variable and never holds the value.
- [ ] `TestNew`: 32 random bytes give 64 characters in hexadecimal, the maximum
  of the spec.
- [ ] `TestSealer_RefusesAnotherConnection`: a text that was sealed for
  connection A does not open for connection B. Nor does one with a changed byte,
  or with another key.
- [ ] Write the code. Run `make check`. Expected: pass.

### Task 5: the client to other platforms

**Files:** `internal/peer/`

**Produces:**

```go
type Details struct{ Endpoints []ocpi230http.Endpoint }

func (c Client) Discover(ctx context.Context, versions types.URL, token ocpi230http.CredentialsToken) (Details, error)
func (c Client) Post(ctx context.Context, endpoint types.URL, token ocpi230http.CredentialsToken, ours ocpi230http.Credentials) (ocpi230http.Credentials, error)
func (c Client) Put(ctx context.Context, endpoint types.URL, token ocpi230http.CredentialsToken, ours ocpi230http.Credentials) (ocpi230http.Credentials, error)
func (c Client) Delete(ctx context.Context, endpoint types.URL, token ocpi230http.CredentialsToken) error
```

The errors are `ErrNoAnswer`, `ErrRefused` (with both status codes),
`ErrVersion` and `ErrEndpoints`.

- [ ] `TestDiscover`, against `httptest.NewTLSServer`: two GET requests with the
  token in Base64 and new message IDs, and no `OCPI-to-*` or `OCPI-from-*`
  header, because those "SHALL NOT be used with these modules" (Message Routing
  Headers).
- [ ] `TestDiscover_Refuses`, a table: no 2.3.0 gives `ErrVersion`; no
  `credentials` gives `ErrEndpoints`; an `http` URL in the list, a redirect,
  HTML, a body of 1 MiB and one byte, and a server that never answers give
  `ErrNoAnswer`.
- [ ] `TestDial_RefusesPrivateAddresses`, a table: `127.0.0.1`, `::1`,
  `10.0.0.1`, `fd00::1`, `::ffff:10.0.0.1` and a host name that resolves to one
  of them are refused by default and accepted with the setting.
  `169.254.169.254` and `fe80::1` are always refused.
- [ ] `TestErrors_HoldNoToken`: no error text has the token.
- [ ] Write the code. Run `make check`. Expected: pass.

### Task 6: Versions and Credentials

**Files:** `internal/handshake/receiver.go`, `internal/ocpiserver/`

**Consumes:** `registry`, `tokens` and `peer`.

- [ ] `TestCredentials_Answers`: one case for each row of "Answers".
- [ ] `TestVersionDetails_LeavesOutCustomModules`: `locations` is listed and
  `nltnm-tokens` is not.
- [ ] `TestPost_TwoAtOnce`, on PostgreSQL: one answer is 201 and the other is
  405.
- [ ] `TestGet_ReturnsTheTokenOfTheCaller`: the token in the answer is the one
  of the request.
- [ ] `FuzzCredentialsRequest`: the headers and the body never cause a panic or
  an HTTP 5xx.
- [ ] Write the code. Run `make check test-fuzz`. Expected: pass.

### Task 7: our side of the handshake, and the connections service

**Files:** `internal/handshake/sender.go`, `internal/connections/`

**Consumes:** `ocpiapi/connections` v0.1.0.

- [ ] `TestRegister_AnotherInstanceAnswers`, on PostgreSQL: two cores on one
  database. The fake platform calls the second one with our new token during the
  POST, and gets the version details.
- [ ] `TestRegister_LostAnswer`: the fake platform registers us and closes the
  connection. Our connection goes, and the error says what the other operator
  must do. It holds no token.
- [ ] `TestUpdateCredentials_LostAnswer`: the fake platform saves the new token
  and closes the connection. Both of our tokens still work, also after a renewal
  that is refused. A renewal that succeeds removes them.
- [ ] `TestUpdateCredentials_Refused`: only the old token still works.
- [ ] `TestService_Errors`: one case for each row of the gRPC status table.
- [ ] `TestDeleteConnection_NoAnswer`: the connection goes, and the response
  says that the other platform was not told.
- [ ] `TestListConnections_NoTokens`: no response but the one of
  `CreateConnection` has a token.
- [ ] Write the code. Run `make check`. Expected: pass.

### Task 8: the Core API

**Files:** `internal/coreapi/`

- [ ] `TestContract`: each answer is valid against the schemas of
  `ocpicontract.OpenAPI()`.
- [ ] `TestCallers`, a table of the three operations by four callers (gateway,
  modules, CSMS, no token): 200, 401 or 403 as the contract says. A module that
  asks for an endpoint gets 403.
- [ ] `TestTokenCheck`: a registered, a `PENDING`, an old and an unknown token.
- [ ] `BenchmarkTokenCheck` and `BenchmarkFindParty`: the named hot paths of
  testing.md.
- [ ] Write the code. Run `make check test-bench`. Expected: pass.

### Task 9: the program and the install

**Files:** `cmd/ocpi/`, `Dockerfile`, `compose.yaml`, `modules.conf`,
`README.md`

- [ ] `TestRun_StopsCleanly`: after SIGTERM, a running request ends and the
  program exits with 0.
- [ ] `compose.yaml` starts PostgreSQL 16 and the core, and publishes both ports
  on `127.0.0.1` only. Until M3, the operator puts a proxy with TLS in front of
  port 8180.
- [ ] Run the commands of the README on a clean host. Expected: `docker compose
  up --wait` ends with 0, and `POST /v1/connections` returns a token.

### Task 10: the exit gate

**Files:** `e2e/handshake_e2e_test.go`, `e2e/compose.e2e.yaml`, `e2e/tlsproxy/`,
`e2e/gocpi/`

Each install is a compose project of its own, with private addresses allowed. A
small proxy ends TLS for both, with a test CA that the core reads through
`SSL_CERT_FILE`.

- [ ] `TestHandshake_TwoInstalls`, with the comment `// Scenario: M2 exit gate
  "two installs register with each other"`: register, renew from each side, and
  unregister. After each step, both sides list the same status, and every old
  token gets 401.
- [ ] `TestHandshake_Gocpi`, twice: `gocpi` registers with us, and we register
  with `gocpi`.
- [ ] When the two disagree, the text of the spec decides. Record each
  difference in `e2e/gocpi/README.md`.
- [ ] Run `make test`. Expected: pass, with `e2e` in the output.

## Left for later

| What | Where |
| --- | --- |
| TLS on the public port, and the gateway as the only public port | M3 |
| The token check takes the `OCPI-from-*` party | M3 |
| OpenAPI, MCP tools and website of `ocpiapi` | M4 |
| An agreement to use a custom module with one platform | M4 or later |
| Automatic renewal each month, which the spec advises | After M5 |
| A list of endpoints that the operator requires from a platform (3003) | After M5 |
