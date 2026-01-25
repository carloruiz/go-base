package embedding

import (
	"context"

	"github.com/pgvector/pgvector-go"
)

// Embedder generates text embeddings.
type Embedder interface {
	// EmbedText generates an embedding vector for the given text.
	EmbedText(ctx context.Context, text string) (pgvector.Vector, error)
}
