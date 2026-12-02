-- name: CreateUser :one
INSERT INTO
    users (
        id,
        created_at,
        updated_at,
        email,
        is_chirpy_red,
        hashed_password
    )
VALUES
    (gen_random_uuid(), now(), now(), $1, FALSE, $2)
RETURNING
    id,
    created_at,
    updated_at,
    is_chirpy_red,
    email;

-- name: DeleteAllUsers :exec
DELETE FROM users;

-- name: GetUserByUUID :one
SELECT
    id,
    created_at,
    updated_at,
    is_chirpy_red,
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
    is_chirpy_red,
    email
FROM
    users
WHERE
    email = $1;

-- name: GetUserWithHashByEmail :one
SELECT
    id,
    created_at,
    updated_at,
    email,
    is_chirpy_red,
    hashed_password
FROM
    users
WHERE
    email = $1;

-- name: UpdateUserHashedPasswordEmailById :one
UPDATE users
SET
    hashed_password = $1,
    email = $2,
    updated_at = now()
WHERE
    id = $3
RETURNING
    id,
    created_at,
    updated_at,
    is_chirpy_red,
    email;

-- name: GetUserWithHashByUUID :one
SELECT
    id,
    created_at,
    updated_at,
    email,
    is_chirpy_red,
    hashed_password
FROM
    users
WHERE
    id = $1;

-- name: UpdateUserIsChirpyRed :one
UPDATE users
SET
    is_chirpy_red = $1
WHERE
    id = $2
RETURNING
    id,
    created_at,
    updated_at,
    is_chirpy_red,
    email;