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
