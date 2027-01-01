# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- The core makes, hashes and encrypts credentials tokens (ADR 0020).
- The rules of a connection: its roles, its endpoints, and the one that belongs to
  a party.
- The tables of the connections to other platforms.
- The core reads its settings from a closed list of environment variables (ADR
  0021).
- The client for the Versions and Credentials modules of other platforms. It
  refuses private addresses, redirects and answers above 1 MiB.
- The PostgreSQL store, with the roles of this platform. sqlc generates its
  queries, and CI checks that the generated code is up to date (ADR 0022).
- The private APIs run on one address: the connections service in gRPC and as
  REST, and the Core API.
- The store of the connections. A registration replaces the tokens of both
  directions in one transaction. During a renewal, the old and the new token
  both work until the other platform accepts the new one.
- The connections are listed in pages, and the search for a party gives the
  connection and the endpoint to use, direct before through a Hub.
- The server for other platforms, with Versions and Credentials of OCPI 2.3.0. It
  checks the token before the path, and each registration gives a new token.
- The Core API. The gateway checks tokens, and finds parties and their endpoints.
  A module finds parties.
- Our side of the handshake: invite a platform, register with one, renew the
  tokens and end a connection.
- The connections service of `ocpiapi`: our own roles, and invite, register,
  renew, list and end a connection.
- The program `ocpi`, its Docker image and a Compose file start the core with a
  PostgreSQL 16. The README shows how to invite and register platforms.
- The end-to-end tests: two installs register, renew and unregister with each
  other, and the core does the same with gocpi, an independent implementation.

### Documentation

- Four decisions about the shape of the engine (ADR 0023 to 0026): OCPI 2.3.0 and
  2.2.1 only, the core as the only entrance, modules that are turned on through
  the API, and an address for each operator.
- `docs/plans/m2-core.md` is the plan of the core: the settings, the handshake,
  the connections service and the tests. ADR 0018 to 0022 record its decisions.
- `docs/repositories.md` shows the seven released module libraries, and the work
  by milestone.
- The guides name the test levels that each command runs, the level of an
  example, the lint rules that are off, and what a release needs.
- Four decisions: the API for a CSMS, the conversion between versions, missing
  fields, and an independent implementation in the tests (ADR 0014 to 0017).
- Each functional module has two repositories, a library and a program
  (ADR 0013). `docs/repositories.md` maps every repository of the engine.
- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.

### Build System

- `ocpi` uses `ocpiapi` v0.1.0, the first release of that module.
- The integration tests run on PostgreSQL 16, the oldest supported version.
- CI finishes the run of every push to `main`. After a force push, the API check
  compares with the commit that was replaced, not with the new one.
- `make format` wraps lines at 80 columns, the limit of `make lint`.
- `make api-diff` ignores a local `go.work`.
- `scripts/release.sh` checks the exact tag on origin, and the Release workflow does
  not create a tag that is missing.
- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- CI and the Weekly workflow run the tests on the latest stable Go only. The
  other CI jobs still compile the module with the minimum version in `go.mod`.
- CI runs the short checks in one job. The Weekly workflow runs on Sundays and on
  `release/` branches, not on each merge to `main`. The Dependency Review
  workflow is removed; `govulncheck` still checks each pull request.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.
- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.
- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.
- A new major version, such as `/v2`, no longer stops the API check of CI and
  `make api-diff`. They read the old module path from the old commit.
- `scripts/release.sh` and the Release workflow succeed when the other one
  creates the GitHub release first.
- The release notes keep a link whose label and definition differ in case.
- `make pkgsite` runs in the foreground, so it shows why it cannot start.

## [v0.1.0] - 2026-12-28

The first release. The API can change in any version before v1.0.0.

### ⚠ BREAKING CHANGES

- The repository `ocpi-core` is now `ocpi`. The module path is
  `github.com/evcorehq/ocpi`, and the root package is `ocpi`.

### Features

- Add `internal/migrate`, the runner of the database migrations, on
  golang-migrate (ADR 0010). Instances that start at once apply
  each migration once.

### Build System

- The links follow the new names of `ocpicontract`, `ocpigateway` and `ocpisdk`
  (ADR 0012).
- Integration tests run on PostgreSQL 19 with `testdb` of testkit.
- Add the obligations registry, `internal/obligations`. Its test fails when a
  recorded concurrent-writer or query-count test no longer exists.

- Add the shared tooling of the EVCore Go repositories: CI, Makefile,
  release scripts, docs layout, AGENTS.md and the license files.
- Adopt the testing policy in [docs/testing.md](docs/testing.md): four test
  levels, set by file name and build constraint, and a coverage floor per
  package. CI checks both.
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.
- `scripts/annotate-go-diagnostics.sh` escapes its messages in bash 3.2 of macOS
  too. Its tests failed there, so `scripts/release.sh` stopped before the tag.

### Documentation

- Each package below the root has a README. `make readmes` writes them from the
  Go doc comments, and CI checks them.
- The package comment tells what the core does, what works today and which
  modules to use now.
- Check the data model of the core against OCPI 2.3.0, 2.2.1 and 2.1.1, in
  [docs/data-model.md](docs/data-model.md).
- Record the decisions of the engine plan (D1, D4 and E1 to E5) and the use
  of testkit in [docs/adr](docs/adr/README.md).
- Accept the open proposals of ADR 0005, 0008, 0009 and 0010.
- Record that `evcorehq/ocpi` installs the engine, by default with only the
  mandatory modules (ADR 0011).
