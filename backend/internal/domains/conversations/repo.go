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

// CreateConversationParams contains the parameters for creating a new conversation.
type CreateConversationParams struct {
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Title          string
}

// CreateConversation creates a new conversation (DB only).
func CreateConversation(ctx context.Context, db *database.DB, params CreateConversationParams) (sqlc.Conversation, error) {
	return db.CreateConversation(ctx, sqlc.CreateConversationParams{
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Title:          params.Title,
	})
}

// GetConversation retrieves a conversation by ID, verifying ownership.
// Returns dbutil.ErrNotFound if not found or not owned by the user/org.
func GetConversation(ctx context.Context, db *database.DB, id, userID, orgID uuid.UUID) (sqlc.Conversation, error) {
	conv, err := db.GetConversation(ctx, sqlc.GetConversationParams{
		ID:             id,
		UserID:         userID,
		OrganizationID: orgID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.Conversation{}, dbutil.ErrNotFound
		}
		return sqlc.Conversation{}, err
	}
	return conv, nil
}

// ListConversations retrieves all conversations for a user in an organization.
func ListConversations(ctx context.Context, db *database.DB, userID, orgID uuid.UUID) ([]sqlc.Conversation, error) {
	return db.ListConversationsForUser(ctx, sqlc.ListConversationsForUserParams{
		UserID:         userID,
		OrganizationID: orgID,
	})
}

// ListMessages retrieves all messages for a conversation.
func ListMessages(ctx context.Context, db *database.DB, conversationID uuid.UUID) ([]sqlc.ConversationMessage, error) {
	return db.ListConversationMessages(ctx, conversationID)
}

// CreateMessageParams contains the parameters for creating a message.
type CreateMessageParams struct {
	ConversationID uuid.UUID
	Content        string
	AiMessage      bool
}

// CreateMessage adds a message to a conversation (DB only).
func CreateMessage(ctx context.Context, db *database.DB, params CreateMessageParams) (sqlc.ConversationMessage, error) {
	return db.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{
		ConversationID: params.ConversationID,
		Content:        params.Content,
		AiMessage:      params.AiMessage,
	})
}

// TouchConversation updates the conversation's updated_at timestamp.
func TouchConversation(ctx context.Context, db *database.DB, conversationID uuid.UUID) error {
	return db.TouchConversation(ctx, conversationID)
}

// DeleteConversation deletes a conversation by ID.
func DeleteConversation(ctx context.Context, db *database.DB, id uuid.UUID) error {
	return db.DeleteConversation(ctx, id)
}

// GetMessage retrieves a message by ID.
func GetMessage(ctx context.Context, db *database.DB, id uuid.UUID) (sqlc.ConversationMessage, error) {
	msg, err := db.GetConversationMessage(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.ConversationMessage{}, dbutil.ErrNotFound
		}
		return sqlc.ConversationMessage{}, err
	}
	return msg, nil
}

// DeleteMessage deletes a message by ID.
func DeleteMessage(ctx context.Context, db *database.DB, id uuid.UUID) error {
	return db.DeleteConversationMessage(ctx, id)
}

// GenerateTitle creates a title from the first 10 words of the content.
func GenerateTitle(content string) string {
	words := strings.Fields(content)
	if len(words) > 10 {
		return strings.Join(words[:10], " ") + "..."
	}
	return strings.Join(words, " ")
}
