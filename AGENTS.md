# AGENTS.md

This file is for people and coding agents who change `ocpi`. It lists
the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocpi` is the core of the EVCore OCPI engine: Versions, Credentials, the
party registry, the Core API that the modules call, and the only entrance for
other platforms (ADR 0024).

What belongs here:

- Serve the Versions and Credentials modules, and call those of another platform
  (ADR 0018).
- Hold the parties, their roles, endpoints and tokens.
- Forward the requests between other platforms and the modules, in both
  directions (ADR 0024, milestone M3, not built yet).
- Serve the Core API.

What belongs to another piece. Do not add it here:

- Terminate TLS: a proxy or a load balancer in front of the core.
- Serve Locations, Sessions, CDRs or another functional module: one repository
  each, `ocpi-module-<name>`.
- Define the Core API:
  [ocpicontract](https://github.com/evcorehq/ocpicontract).

## Terminology

The code uses the words of the OCPI spec. Reading the code should feel like
reading the spec.

| Term | Meaning |
| --- | --- |
| Party | A CPO, eMSP or other role, named by `country_code` and `party_id` |
| Platform | A system that hosts one or more parties behind one OCPI connection |
| Credentials token | The token in the `Authorization` header. It names the platform that calls. It is not a Token of the Tokens module |
| Module | A part of OCPI such as Locations or CDRs, and the program of the engine that serves it |
| Sender, Receiver | The interface of the owner of the data, and the interface of the party that gets it |
| Functional module, configuration module | Locations, CDRs and the like, whose messages can be routed; Versions, Credentials and Hub Client Info, whose messages cannot |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).
- For `make test-integration` and `make test-coverage`: Docker. The
  integration tests start PostgreSQL 16 with Testcontainers
  (docs/testing.md section 5).

`make api-diff`, `make release-check`, `make test-coverage` and
`make lint-levels` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the OCPI engine.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | The coverage run, then the fuzzers and the end-to-end tests |
| `make check` | Lint, unit, functional, integration and script tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 16 in Docker |
| `make test-e2e` | End-to-end tests only (`*_e2e_test.go`, `-tags=e2e`), two engines in Docker |
| `make test-race` | Unit, functional and integration tests with the race detector |
| `make test-coverage` | Unit, functional and integration tests under `-race`, each package held to its floor (90%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default 5s) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level, set by its name and build constraint; a change adds the tests
  its section 3 asks for.
- **Spec first.** Every OCPI rule cites its version, chapter and section. The
  spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi), at the tag of the
  version: `v2.3.0-ed2` for OCPI 2.3.0 Edition 2.
- **When the spec is not clear,** use the spec text, then the spec examples,
  then the changelog. If none of them settles it, do not enforce a rule, and
  record the gap.
- **Unknown JSON fields are accepted.** OCPI 2.3.0 forbids refusing a payload
  because of a field the spec does not name.
- **Tokens are secrets.** Never log a credentials token, never put one in an
  error, and never send one to a module.
- **Standard library first.** An outside module comes in only with an ADR.
  Add it to `depguard` in `golangci.yml` and to the "Dependencies" table of
  the README, with its reason. Logging is `log/slog`. Tests use `testing`
  only, plus `testdb` for integration tests: no testify.
- **Domain code is pure.** Domain packages know no SQL and no HTTP. Stores
  and clients are ports, with adapters in their own packages.
- **Report, do not decide.** A library returns errors. It never panics, logs
  or exits. Only a `main` package under `./cmd` logs and exits.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the plan leaves a point open that changes an API or
  stored data, write your reading as "Proposal" in the ADR or pull request.
  Do not settle it alone.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
  Mark a breaking change with `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.
