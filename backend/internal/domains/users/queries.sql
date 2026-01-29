-- Users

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

-- User Organizations

-- name: AddUserToOrganization :exec
INSERT INTO user_organizations (user_id, organization_id)
VALUES ($1, $2);

-- name: RemoveUserFromOrganization :exec
DELETE FROM user_organizations
WHERE user_id = $1 AND organization_id = $2;

-- name: IsUserInOrganization :one
SELECT EXISTS (
    SELECT 1 FROM user_organizations
    WHERE user_id = $1 AND organization_id = $2
) AS is_member;

-- User Roles

-- name: AddUserRole :one
INSERT INTO user_roles (user_id, organization_id, role)
VALUES ($1, $2, $3)
RETURNING id, user_id, organization_id, role, created_at;

-- name: RemoveUserRole :exec
DELETE FROM user_roles
WHERE user_id = $1 AND organization_id = $2 AND role = $3;

-- name: ListUserRoles :many
SELECT id, user_id, organization_id, role, created_at
FROM user_roles
WHERE user_id = $1 AND organization_id = $2
ORDER BY created_at;

-- name: ListUserRolesInOrganization :many
SELECT id, user_id, organization_id, role, created_at
FROM user_roles
WHERE organization_id = $1
ORDER BY created_at;

-- name: HasRole :one
SELECT EXISTS (
    SELECT 1 FROM user_roles
    WHERE user_id = $1 AND organization_id = $2 AND role = $3
) AS has_role;

-- Organizations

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
