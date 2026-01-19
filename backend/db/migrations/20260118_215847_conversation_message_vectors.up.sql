CREATE TABLE IF NOT EXISTS conversation_message_vectors (
    message_id UUID PRIMARY KEY REFERENCES conversation_messages(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    content_tsv TSVECTOR,
    embedding VECTOR(768),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_cmv_user_org ON conversation_message_vectors(user_id, organization_id);
CREATE INDEX IF NOT EXISTS idx_cmv_tsv ON conversation_message_vectors USING GIN(content_tsv);
CREATE INDEX IF NOT EXISTS idx_cmv_embedding ON conversation_message_vectors USING HNSW(embedding vector_cosine_ops);
