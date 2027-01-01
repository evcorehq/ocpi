# 0026. Each operator has an address of its own

- Status: Accepted
- Date: 2027-01-01
- Changes: `OCPI_PUBLIC_URL` in [0021](0021-settings-of-the-core.md)

## Context

One install of EVcore can serve several operators. Today the core has one public
URL and one list of own roles, so all operators of an install would look like one
platform.

Other platforms store absolute URLs: the versions URL, and each endpoint of
Version details. To change one, every connection needs an update. So an operator
can move to an install of its own only when its URLs stay the same.

## Decision

- Each operator has a public URL with its own host name, such as
  `https://acme.ocpi.example.com`. It has one from the first day, also when it
  shares the install.
- The own roles, the connections and the tokens belong to an operator.
- The host name of a request selects the operator. The core then accepts only a
  credentials token of that operator. The host name alone gives no access.
- The paths are the same in every install.
- An install with one operator works the same way, with one public URL.

To move an operator:

1. The old install stops accepting writes for this operator, and answers them with
   an error.
2. It waits until the writes that it already accepted end, also those in a
   module. A write that does not end in time gets an error and changes nothing.
3. The data and tokens of the operator go to the new install.
4. The DNS record of its host name changes. Until each platform sees the change,
   the old install goes on refusing writes, or forwards the requests to the new
   one.

No write is then accepted and lost. No other platform has to change its
configuration. Requests can fail during the move, so it needs a time with little
traffic.

## Consequences

- The tables `own_role`, `connection` and `credentials_token` get the id of the
  operator. `ocpp` did the same in its
  [ADR 0040](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0040-operators.md).
- The public URL of an operator is data, set through the private API. The setting
  `OCPI_PUBLIC_URL` ends.
- The proxy in front of the core needs a certificate for each host name, or a
  wildcard certificate, and must pass the host name on.
- A move needs an export and an import of one operator. Neither exists yet. The
  tokens of other platforms are encrypted with the key of the install
  ([ADR 0020](0020-encrypt-tokens-of-other-platforms.md)), so the export has to
  encrypt them again.
