package conversations

import (
	"context"
	"strings"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/carloruiz/compliance/internal/dbutil"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

// ValidateConversationOwnership checks if a conversation exists and belongs to the user/org.
// Returns nil if valid, ErrNotFound if conversation doesn't exist,
// ErrNotAllowed if conversation exists but belongs to different user/org.
func (repo) ValidateConversationOwnership(ctx context.Context, db *database.DB, id, userID, orgID uuid.UUID) error {
	conv, err := db.GetConversationByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.WithStack(dbutil.ErrNotFound)
		}
		return errors.WithStack(err)
	}

	if conv.UserID != userID || conv.OrganizationID != orgID {
		return errors.WithStack(dbutil.ErrNotAllowed)
	}

	return nil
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
			return errors.Wrap(err, "failed to create conversation")
		}

		msg, err = tx.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{
			ConversationID: conv.ID,
			Content:        content,
			AiMessage:      false,
		})
		return errors.Wrap(err, "failed to create conversation message")
	})

	return conv, msg, err
}
