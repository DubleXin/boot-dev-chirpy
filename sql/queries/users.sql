-- name: CreateUser :one
INSERT INTO
    users (id, created_at, updated_at, email)
VALUES
    (gen_random_uuid(), now(), now(), $1)
RETURNING
    *;

-- name: DeleteAllUsers :exec
DELETE FROM users;

-- name: GetUserByUUID :one
SELECT
    id,
    created_at,
    updated_at,
    email
FROM
    users
WHERE
    id = $1;

-- name: GetUserByEmail :one
SELECT
    id,
    created_at,
    updated_at,
    email
FROM
    users
WHERE
    email = $1;