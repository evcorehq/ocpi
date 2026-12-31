# 0013. Two repositories per module: a library and a program

- Status: Accepted
- Date: 2026-12-31
- Changes: the row of the modules in
  [0007](0007-repositories-and-header-prefix.md), and the messages libraries in
  [0003](0003-library-names-use-full-version-digits.md)

## Context

Two rules contradict each other for the messages of a module:

- Each piece of the engine is one repository, usable alone
  ([ADR 0007](0007-repositories-and-header-prefix.md)).
- Each OCPI version has one messages library
  ([ADR 0003](0003-library-names-use-full-version-digits.md)).

`ocpi230messages` followed the second rule. It holds the requests of every
module, so a change in Tariffs gives Locations a new version too.

Its packages do not import each other. They share about 550 lines that read
URLs, parameters and owners, and the code for PATCH.

## Options

| | A. One repository per module | B. A library and a program per module | C. One messages library per version |
| --- | --- | --- | --- |
| Repositories for the 9 modules | 9 | 18 | 9, and 3 libraries |
| Release of one module alone | Yes | Yes | The program only |
| Dependencies of a project that needs only the messages | Those of the program too, such as the PostgreSQL driver | The types and HTTP libraries | The types and HTTP libraries |

## Decision

Option B, chosen by the maintainer on 2026-12-31. Each functional module has two
repositories:

| Repository | Holds |
| --- | --- |
| `ocpi<name>`, such as `ocpilocations` | The library: the requests and the responses of the module, as complete HTTP messages, and their rules. It opens no connection and no database |
| `ocpi-module-<name>`, such as `ocpi-module-locations` | The program: the HTTP interfaces, the tables and the published views of the module |

- **Names.** Other projects import the library, so its name has no hyphen
  ([ADR 0012](0012-repository-names-without-hyphens.md)). Nobody imports the
  program, so it keeps the name of ADR 0007.
- **Versions.** The library holds one package for each OCPI version that has the
  module: `ocpi230`, `ocpi221` and `ocpi211`. So a module needs no new
  repository for an older version.
- **No messages layer.** OCPP needs messages apart from their transport. OCPI is
  a REST interface: the method, the URL, the headers and the body together are
  the message. So the library of a module reads and writes all of them.
- **HTTP.** `ocpi230http` keeps only what every module, the core and the gateway
  share: the credentials token, the message IDs, the routing headers, the pages,
  the response format, Versions, Credentials and the JSON. The shared code for
  URLs, parameters and PATCH moves there, as public API.
- **Types and HTTP.** They stay one library per version. The objects contain
  each other: a CDR holds tariffs, and a command holds a token.
- **`ocpi230messages` ends.** Its packages move to the libraries with their
  tests. Then the module is marked as deprecated and the repository is
  archived. Its release v0.1.0 stays available.

[The repository map](../repositories.md) lists every repository, what it
depends on and when it is needed.

## Consequences

- A project can use the messages of one module without the engine, and without
  the other modules.
- A module is released alone.
- There are more repositories to keep. A change of the shared tooling is a pull
  request in each one.
- A change of a library reaches its program with a second pull request.
- `ocpi221messages` and `ocpi211messages` are not needed.
