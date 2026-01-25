package conversations

import (
	"context"
	"strings"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
)

// repo provides database operations for conversations.
type repo struct{}

// Repo is the singleton instance for conversation repository operations.
var Repo repo

// generateTitle creates a title from the first 10 words of the content.
func generateTitle(content string) string {
	words := strings.Fields(content)
	if len(words) > 10 {
		return strings.Join(words[:10], " ") + "..."
	}
	return strings.Join(words, " ")
}

// CreateConversation creates a conversation and its first message in a transaction.
// The title is auto-generated from the first 10 words of the content.
func (repo) CreateConversation(ctx context.Context, db *database.DB, userID, organizationID uuid.UUID, content string) (sqlc.Conversation, sqlc.ConversationMessage, error) {
	var conv sqlc.Conversation
	var msg sqlc.ConversationMessage

	err := db.WithTx(ctx, func(tx *database.DB) error {
		var err error
		conv, err = tx.CreateConversation(ctx, sqlc.CreateConversationParams{
			UserID:         userID,
			OrganizationID: organizationID,
			Title:          generateTitle(content),
		})
		if err != nil {
			return err
		}

		msg, err = tx.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{
			ConversationID: conv.ID,
			Content:        content,
			AiMessage:      false,
		})
		return err
	})

	return conv, msg, errors.Wrap(err, "failed to create conversation")
}
