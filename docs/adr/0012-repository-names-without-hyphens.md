# 0012. The names of the Go repositories have no hyphens

- Status: Accepted
- Date: 2026-12-28
- Changes: the names in [0007](0007-repositories-and-header-prefix.md)

## Context

The Go convention is that the last element of an import path is the package
name. A package name cannot hold a hyphen, so the import path `ocpi-contract`
did not show the name of its package, `ocpicontract`.

## Decision

The repositories take the name of their root package:

| Old name | New name |
| --- | --- |
| `ocpi-contract` | `ocpicontract` |
| `ocpi-gateway` | `ocpigateway` |
| `ocpi-sdk-go` | `ocpisdk` |

The module path of each one follows its repository name. A product that nobody
imports may keep a hyphen in its name.

## Consequences

- An import needs no alias.
- None of the three had a release, so no published version breaks.
- An SDK in another language can still have its own repository, next to
  `ocpisdk`.
- The names of the module repositories, `ocpi-module-<name>` in ADR 0007, need
  the same check when the first one starts.
- GitHub redirects the old addresses as long as no repository takes an old name,
  so no new repository may use one.
