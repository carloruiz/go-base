-- name: CreateConversation :one
INSERT INTO conversations (user_id, organization_id, title)
VALUES ($1, $2, $3)
RETURNING id, user_id, organization_id, title, created_at, updated_at;

-- name: GetConversation :one
SELECT id, user_id, organization_id, title, created_at, updated_at
FROM conversations
WHERE id = $1 AND user_id = $2 AND organization_id = $3;

-- name: GetConversationByID :one
SELECT id, user_id, organization_id, title, created_at, updated_at
FROM conversations
WHERE id = $1;

-- name: ListConversationsForUser :many
SELECT id, user_id, organization_id, title, created_at, updated_at
FROM conversations
WHERE user_id = $1 AND organization_id = $2
ORDER BY updated_at DESC;

-- name: UpdateConversationTitle :one
UPDATE conversations
SET title = $2, updated_at = now()
WHERE id = $1
RETURNING id, user_id, organization_id, title, created_at, updated_at;

-- name: DeleteConversation :exec
DELETE FROM conversations
WHERE id = $1;

-- name: TouchConversation :exec
UPDATE conversations
SET updated_at = now()
WHERE id = $1;
