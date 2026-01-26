package conversations

import (
	"context"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/carloruiz/compliance/internal/embedding"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
)

// Task generates and stores an embedding for a message.
type Task struct {
	Embedder       embedding.Embedder
	DB             *database.DB
	MessageID      uuid.UUID
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Content        string
}

// Name implements queue.Task.
func (t *Task) Name() string {
	return "generate_embedding"
}

// Execute implements queue.Task.
func (t *Task) Execute(ctx context.Context) error {
	vector, err := t.Embedder.EmbedText(ctx, t.Content)
	if err != nil {
		return errors.Wrap(err, "failed to generate embedding")
	}

	err = t.DB.UpsertConversationMessageVector(ctx, sqlc.UpsertConversationMessageVectorParams{
		MessageID:      t.MessageID,
		UserID:         t.UserID,
		OrganizationID: t.OrganizationID,
		ToTsvector:     []byte(t.Content),
		Embedding:      vector,
	})
	if err != nil {
		return errors.Wrap(err, "failed to store embedding")
	}

	return nil
}
