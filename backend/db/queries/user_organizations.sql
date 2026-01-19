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
