-- name: CreateRefreshToken :one
INSERT INTO
    refresh_tokens (
        token,
        created_at,
        updated_at,
        expires_at,
        revoked_at,
        user_id
    )
VALUES
    ($1, now(), now(), $2, NULL, $3)
RETURNING
    created_at;

-- name: GetUserByRefreshToken :one
SELECT
    users.id,
    refresh_tokens.expires_at,
    refresh_tokens.revoked_at
FROM
    refresh_tokens
    INNER JOIN users ON users.id = refresh_tokens.user_id
WHERE
    refresh_tokens.token = $1;

-- name: UpdateRefreshTokenRevokedAtByToken :exec
UPDATE refresh_tokens
SET
    revoked_at = now(),
    updated_at = now()
WHERE
    token = $1;