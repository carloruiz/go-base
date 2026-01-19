-- name: CreateOrganization :one
INSERT INTO organizations (name)
VALUES ($1)
RETURNING id, name, created_at, updated_at;

-- name: GetOrganization :one
SELECT id, name, created_at, updated_at
FROM organizations
WHERE id = $1;

-- name: GetOrganizationByName :one
SELECT id, name, created_at, updated_at
FROM organizations
WHERE name = $1;

-- name: ListOrganizations :many
SELECT id, name, created_at, updated_at
FROM organizations
ORDER BY created_at DESC;

-- name: UpdateOrganization :one
UPDATE organizations
SET name = $2, updated_at = now()
WHERE id = $1
RETURNING id, name, created_at, updated_at;

-- name: DeleteOrganization :exec
DELETE FROM organizations
WHERE id = $1;

-- name: ListOrganizationsForUser :many
SELECT sqlc.embed(o)
FROM organizations o
JOIN user_organizations uo ON o.id = uo.organization_id
WHERE uo.user_id = $1
ORDER BY o.created_at DESC;
