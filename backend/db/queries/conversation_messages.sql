-- name: CreateConversationMessage :one
INSERT INTO conversation_messages (conversation_id, content, ai_message)
VALUES ($1, $2, $3)
RETURNING id, conversation_id, content, ai_message, created_at;

-- name: GetConversationMessage :one
SELECT id, conversation_id, content, ai_message, created_at
FROM conversation_messages
WHERE id = $1;

-- name: ListConversationMessages :many
SELECT id, conversation_id, content, ai_message, created_at
FROM conversation_messages
WHERE conversation_id = $1
ORDER BY created_at ASC;

-- name: DeleteConversationMessage :exec
DELETE FROM conversation_messages
WHERE id = $1;
