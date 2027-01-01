-- The connections to other platforms (docs/data-model.md). Country codes and
-- party IDs are in upper case, because their case does not matter in OCPI 2.3.0.

CREATE TABLE connection (
    id               uuid        PRIMARY KEY,
    status           text        NOT NULL
        CHECK (status IN ('PENDING', 'REGISTERED')),
    versions_url     text        NOT NULL,
    ocpi_version     text        NOT NULL,
    hub_country_code text        CHECK (hub_country_code = upper(hub_country_code)),
    hub_party_id     text        CHECK (hub_party_id = upper(hub_party_id)),
    created_at       timestamptz NOT NULL,
    CHECK (status = 'PENDING' OR (versions_url <> '' AND ocpi_version <> '')),
    CHECK ((hub_country_code IS NULL) = (hub_party_id IS NULL))
);

-- The pages of the list, and the oldest connection of a party.
CREATE INDEX connection_created_at ON connection (created_at, id);

-- position keeps the order of the other platform.
CREATE TABLE connection_role (
    connection_id  uuid   NOT NULL REFERENCES connection ON DELETE CASCADE,
    country_code   text   NOT NULL CHECK (country_code = upper(country_code)),
    party_id       text   NOT NULL CHECK (party_id = upper(party_id)),
    role           text   NOT NULL,
    position       bigint NOT NULL,
    name           text   NOT NULL,
    website        text,
    logo_url       text,
    logo_thumbnail text,
    logo_category  text,
    logo_type      text,
    logo_width     bigint,
    logo_height    bigint,
    PRIMARY KEY (connection_id, country_code, party_id, role)
);

CREATE INDEX connection_role_party ON connection_role (country_code, party_id);

CREATE TABLE connection_endpoint (
    connection_id uuid   NOT NULL REFERENCES connection ON DELETE CASCADE,
    identifier    text   NOT NULL,
    role          text   NOT NULL CHECK (role IN ('SENDER', 'RECEIVER')),
    position      bigint NOT NULL,
    url           text   NOT NULL,
    PRIMARY KEY (connection_id, identifier, role)
);

-- INCOMING: a token that we made, as its SHA-256 hash. OUTGOING: a token of the
-- other platform, encrypted (ADR 0020).
CREATE TABLE credentials_token (
    id            bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    connection_id uuid        NOT NULL REFERENCES connection ON DELETE CASCADE,
    direction     text        NOT NULL
        CHECK (direction IN ('INCOMING', 'OUTGOING')),
    state         text        NOT NULL CHECK (state IN ('CURRENT', 'PENDING')),
    hash          bytea       UNIQUE CHECK (octet_length(hash) = 32),
    sealed        bytea,
    created_at    timestamptz NOT NULL,
    CHECK ((direction = 'INCOMING') = (hash IS NOT NULL)),
    CHECK ((direction = 'OUTGOING') = (sealed IS NOT NULL))
);

-- One current token per connection and direction. A connection has one pending
-- token for each PUT without a valid answer.
CREATE UNIQUE INDEX credentials_token_current
    ON credentials_token (connection_id, direction) WHERE state = 'CURRENT';

CREATE INDEX credentials_token_connection ON credentials_token (connection_id);

-- Our own roles: the parties that this platform is.
CREATE TABLE own_role (
    country_code   text   NOT NULL CHECK (country_code = upper(country_code)),
    party_id       text   NOT NULL CHECK (party_id = upper(party_id)),
    role           text   NOT NULL,
    position       bigint NOT NULL,
    name           text   NOT NULL,
    website        text,
    logo_url       text,
    logo_thumbnail text,
    logo_category  text,
    logo_type      text,
    logo_width     bigint,
    logo_height    bigint,
    PRIMARY KEY (country_code, party_id, role)
);
