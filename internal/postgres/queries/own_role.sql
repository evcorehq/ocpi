-- name: LockOwnRoles :exec
LOCK TABLE own_role IN SHARE ROW EXCLUSIVE MODE;

-- name: ListOwnRoles :many
SELECT * FROM own_role ORDER BY position;

-- name: DeleteOwnRoles :exec
DELETE FROM own_role;

-- name: AddOwnRoles :exec
INSERT INTO own_role (
    position, country_code, party_id, role, name, website, logo_url,
    logo_thumbnail, logo_category, logo_type, logo_width, logo_height
)
SELECT
    position, item ->> 'country_code', item ->> 'party_id', item ->> 'role',
    item ->> 'name', item ->> 'website', item ->> 'logo_url',
    item ->> 'logo_thumbnail', item ->> 'logo_category', item ->> 'logo_type',
    (item ->> 'logo_width')::bigint, (item ->> 'logo_height')::bigint
FROM json_array_elements(@roles::json) WITH ORDINALITY AS role (item, position);
