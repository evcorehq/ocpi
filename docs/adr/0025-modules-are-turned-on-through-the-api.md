# 0025. Modules are turned on through the API of the core

- Status: Accepted
- Date: 2027-01-01
- Changes: `modules.conf` in
  [0011](0011-one-repository-installs-the-engine.md)

## Context

Today the file `modules.conf` names each interface of each module and its URL. It
says nothing about the versions of a module or the modules that it needs, so the
core cannot check either.

The specification names these dependencies, in the line "Module dependency" in
the introduction of each module chapter (2.3.0 and 2.2.1, Locations, Commands and
Charging Profiles):

| Module | Needs |
| --- | --- |
| Locations | Tariffs, for the Receiver interface |
| Commands | Locations and Sessions |
| Charging Profiles | Sessions |

Modules are optional mostly for people who run this engine in a system of their
own. EVcore turns all of ours on, for everyone.

On custom modules, the specification says (2.3.0 and 2.2.1, Versions, "Custom
Modules"): "These custom moduleIDs MAY only be sent to parties with which there
is an agreement to use a custom module. Do NOT send custom moduleIDs to parties
you are not 100% sure will understand the custom moduleIDs."

## Decision

The private API of the core turns a module on and off, for the whole install.
`modules.conf` ends.

- **Declaration.** Each module has a file that declares its identifier, its
  interfaces, its OCPI versions and the modules that it needs. The call that turns
  it on carries this declaration and the URL.
- **Check.** The core refuses the call when a needed module is off, or does not
  have that version. It refuses to turn off a module that another one needs.
- **No approval.** The token of the API is the permission. No module registers
  itself.
- **Instances.** The URL is the address of the module, so it can be a load
  balancer. The core does not know how many instances are behind it.
- **A module that is down stays in Version details,** and its requests get an
  error. Other platforms store the endpoints.
- **A change of the list** is announced to each registered platform with a PUT on
  its Credentials endpoint (2.3.0 and 2.2.1, Credentials, "Changing endpoints for
  the current version").

For a custom module:

- It has a prefix in its identifier, such as `nltnm-tokens`.
- A platform sees it in Version details only after a setting on its connection,
  which is off by default.
- It keeps its own data. It uses the API of the core and of the other modules, and
  never the shared database of
  [ADR 0005](0005-shared-database-owned-tables.md).

## Consequences

- Version details can differ between two platforms.
- The API that a custom module uses has to stay stable, because we do not control
  its code.
- The list of modules is in the database, so every core instance has the same one.
- `ParseConfig` leaves `ocpicontract`, and the declaration enters it.
- `OCPI_MODULES_FILE` leaves [the settings](0021-settings-of-the-core.md).

## Left open

- The format of the declaration. The change of the contract settles it.
