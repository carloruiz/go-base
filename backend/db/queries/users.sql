-- name: CreateUser :one
INSERT INTO users (email, name, sso_provider, sso_subject)
VALUES ($1, $2, $3, $4)
RETURNING id, email, name, sso_provider, sso_subject, created_at, updated_at;

-- name: GetUser :one
SELECT id, email, name, sso_provider, sso_subject, created_at, updated_at
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, email, name, sso_provider, sso_subject, created_at, updated_at
FROM users
WHERE email = $1;

-- name: GetUserBySSO :one
SELECT id, email, name, sso_provider, sso_subject, created_at, updated_at
FROM users
WHERE sso_provider = $1 AND sso_subject = $2;

-- name: ListUsers :many
SELECT id, email, name, sso_provider, sso_subject, created_at, updated_at
FROM users
ORDER BY created_at DESC;

-- name: UpdateUser :one
UPDATE users
SET name = $2, email = $3, updated_at = now()
WHERE id = $1
RETURNING id, email, name, sso_provider, sso_subject, created_at, updated_at;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: ListUsersInOrganization :many
SELECT sqlc.embed(u)
FROM users u
JOIN user_organizations uo ON u.id = uo.user_id
WHERE uo.organization_id = $1
ORDER BY u.created_at DESC;
