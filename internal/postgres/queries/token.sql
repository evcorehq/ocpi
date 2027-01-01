-- name: AddIncomingToken :exec
INSERT INTO credentials_token (connection_id, direction, state, hash, created_at)
VALUES (@connection_id, 'INCOMING', @state, @hash, clock_timestamp());

-- name: AddOutgoingToken :exec
INSERT INTO credentials_token
    (connection_id, direction, state, sealed, created_at)
VALUES (@connection_id, 'OUTGOING', 'CURRENT', @sealed, clock_timestamp());

-- name: HasToken :one
SELECT EXISTS (
    SELECT FROM credentials_token
    WHERE connection_id = @connection_id AND hash = @hash
);

-- HasNewPendingToken reports whether a PUT is running: a PENDING token older
-- than 2 minutes belongs to no running PUT.
-- name: HasNewPendingToken :one
SELECT EXISTS (
    SELECT FROM credentials_token
    WHERE connection_id = @connection_id AND state = 'PENDING'
        AND created_at > clock_timestamp() - interval '2 minutes'
);

-- name: GetOutgoingToken :one
SELECT sealed FROM credentials_token
WHERE connection_id = @connection_id AND direction = 'OUTGOING'
    AND state = 'CURRENT';

-- name: DeleteTokens :exec
DELETE FROM credentials_token WHERE connection_id = @connection_id;

-- name: DeletePendingToken :exec
DELETE FROM credentials_token
WHERE connection_id = @connection_id AND hash = @hash AND state = 'PENDING';
