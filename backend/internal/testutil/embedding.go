package testutil

import (
	"context"
	"time"

	"github.com/carloruiz/compliance/internal/embedding"
	"github.com/carloruiz/compliance/internal/queue"
	"github.com/pgvector/pgvector-go"
)

// MockEmbedder is a test embedder that returns zero vectors.
type MockEmbedder struct{}

// EmbedText implements embedding.Embedder.
func (m *MockEmbedder) EmbedText(ctx context.Context, text string) (pgvector.Vector, error) {
	return pgvector.NewVector(make([]float32, 768)), nil
}

// Ensure MockEmbedder implements embedding.Embedder.
var _ embedding.Embedder = (*MockEmbedder)(nil)

// TestQueue returns a queue suitable for testing.
func TestQueue() *queue.Queue {
	q := queue.New(100, 1, time.Second)
	q.Start()
	return q
}

// TestEmbedder returns a mock embedder for testing.
func TestEmbedder() embedding.Embedder {
	return &MockEmbedder{}
}
