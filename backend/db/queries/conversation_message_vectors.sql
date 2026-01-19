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
