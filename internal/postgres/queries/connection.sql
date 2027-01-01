-- The times come from the clock of the database, which every core shares.

-- name: AddConnection :one
INSERT INTO connection (id, status, versions_url, ocpi_version, created_at)
VALUES (gen_random_uuid(), 'PENDING', @versions_url, '', clock_timestamp())
RETURNING *;

-- name: LockConnection :one
SELECT status FROM connection WHERE id = @id FOR UPDATE;

-- name: RegisterConnection :exec
UPDATE connection
SET status = 'REGISTERED', versions_url = @versions_url,
    ocpi_version = @ocpi_version, hub_country_code = @hub_country_code,
    hub_party_id = @hub_party_id
WHERE id = @id;

-- name: DeleteConnection :execrows
DELETE FROM connection WHERE id = @id;

-- name: GetConnection :one
SELECT * FROM connection WHERE id = @id;

-- name: GetConnectionByToken :one
SELECT connection.* FROM connection
JOIN credentials_token ON credentials_token.connection_id = connection.id
WHERE credentials_token.hash = @hash;

-- name: ListConnections :many
SELECT * FROM connection
WHERE (created_at, id) > (@after_created_at::timestamptz, @after_id::uuid)
ORDER BY created_at, id
LIMIT @max_connections;

-- name: ListConnectionsOfParty :many
SELECT * FROM connection
WHERE status = 'REGISTERED' AND id IN (
    SELECT connection_id FROM connection_role
    WHERE country_code = @country_code AND party_id = @party_id
)
ORDER BY created_at, id;

-- name: ListRoles :many
SELECT * FROM connection_role
WHERE connection_id IN (
    SELECT id::uuid FROM json_array_elements_text(@connection_ids::json) AS id
)
ORDER BY connection_id, position;

-- name: ListRolesOfParty :many
SELECT * FROM connection_role
WHERE connection_id = @connection_id AND country_code = @country_code
    AND party_id = @party_id
ORDER BY position;

-- name: ListEndpoints :many
SELECT * FROM connection_endpoint
WHERE connection_id IN (
    SELECT id::uuid FROM json_array_elements_text(@connection_ids::json) AS id
)
ORDER BY connection_id, position;

-- name: FindEndpoints :many
SELECT * FROM connection_endpoint
WHERE connection_id IN (
    SELECT id::uuid FROM json_array_elements_text(@connection_ids::json) AS id
) AND identifier = @identifier AND role = @role;

-- name: DeleteRoles :exec
DELETE FROM connection_role WHERE connection_id = @connection_id;

-- name: AddRoles :exec
INSERT INTO connection_role (
    connection_id, position, country_code, party_id, role, name, website,
    logo_url, logo_thumbnail, logo_category, logo_type, logo_width, logo_height
)
SELECT
    @connection_id, position, item ->> 'country_code', item ->> 'party_id',
    item ->> 'role', item ->> 'name', item ->> 'website', item ->> 'logo_url',
    item ->> 'logo_thumbnail', item ->> 'logo_category', item ->> 'logo_type',
    (item ->> 'logo_width')::bigint, (item ->> 'logo_height')::bigint
FROM json_array_elements(@roles::json) WITH ORDINALITY AS role (item, position);

-- name: DeleteEndpoints :exec
DELETE FROM connection_endpoint WHERE connection_id = @connection_id;

-- name: AddEndpoints :exec
INSERT INTO connection_endpoint (connection_id, position, identifier, role, url)
SELECT
    @connection_id, position, item ->> 'identifier', item ->> 'role',
    item ->> 'url'
FROM json_array_elements(@endpoints::json)
    WITH ORDINALITY AS endpoint (item, position);
