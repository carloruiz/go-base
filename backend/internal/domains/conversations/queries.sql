-- Conversations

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

-- Conversation Messages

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

-- Conversation Message Vectors (Embeddings)

-- name: UpsertConversationMessageVector :exec
INSERT INTO conversation_message_vectors (message_id, user_id, organization_id, content_tsv, embedding)
VALUES ($1, $2, $3, to_tsvector('english', $4), $5)
ON CONFLICT (message_id) DO UPDATE SET
    content_tsv = to_tsvector('english', $4),
    embedding = $5;

-- name: SearchMessages :many
WITH keyword_search AS (
  SELECT cmv.message_id,
         ROW_NUMBER() OVER (ORDER BY ts_rank(cmv.content_tsv, plainto_tsquery('english', $1)) DESC) as rank
  FROM conversation_message_vectors cmv
  WHERE cmv.content_tsv @@ plainto_tsquery('english', $1)
    AND cmv.user_id = $3
    AND cmv.organization_id = $4
  LIMIT $5
),
semantic_search AS (
  SELECT cmv.message_id,
         ROW_NUMBER() OVER (ORDER BY cmv.embedding <=> $2 ASC) as rank
  FROM conversation_message_vectors cmv
  WHERE cmv.embedding IS NOT NULL
    AND cmv.user_id = $3
    AND cmv.organization_id = $4
  LIMIT $5
)
SELECT
    COALESCE(k.message_id, s.message_id) AS message_id,
    (COALESCE(1.0 / (60 + k.rank), 0.0) +
     COALESCE(1.0 / (60 + s.rank), 0.0)) AS rrf_score
FROM keyword_search k
FULL OUTER JOIN semantic_search s ON k.message_id = s.message_id
ORDER BY rrf_score DESC
LIMIT $6;
