package repo

import (
	"context"
	"strings"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrMessageNotFound      = errors.New("message not found")
)

// ConversationWithMessages holds a conversation and its messages.
type ConversationWithMessages struct {
	Conversation sqlc.Conversation
	Messages     []sqlc.ConversationMessage
}

// CreateConversationParams contains the parameters for creating a new conversation.
type CreateConversationParams struct {
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Content        string // First message content; title is generated from this
}

// CreateConversationResult contains the result of creating a conversation.
type CreateConversationResult struct {
	Conversation sqlc.Conversation
	Message      sqlc.ConversationMessage
}

// CreateConversation creates a new conversation with its first message in a transaction.
// Title is auto-generated from the first 10 words of the content.
func CreateConversation(ctx context.Context, db *database.DB, params CreateConversationParams) (CreateConversationResult, error) {
	var result CreateConversationResult

	err := db.WithTx(ctx, func(tx *database.DB) error {
		var err error
		result.Conversation, err = tx.CreateConversation(ctx, sqlc.CreateConversationParams{
			UserID:         params.UserID,
			OrganizationID: params.OrganizationID,
			Title:          generateTitle(params.Content),
		})
		if err != nil {
			return err
		}

		result.Message, err = tx.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{
			ConversationID: result.Conversation.ID,
			Content:        params.Content,
			AiMessage:      false,
		})
		return err
	})

	return result, err
}

// GetConversation retrieves a conversation with all messages by ID, verifying ownership.
// Returns ErrConversationNotFound if not found or not owned by the user/org.
func GetConversation(ctx context.Context, db *database.DB, id, userID, orgID uuid.UUID) (ConversationWithMessages, error) {
	conv, err := db.GetConversation(ctx, sqlc.GetConversationParams{
		ID:             id,
		UserID:         userID,
		OrganizationID: orgID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ConversationWithMessages{}, ErrConversationNotFound
		}
		return ConversationWithMessages{}, err
	}

	msgs, err := db.ListConversationMessages(ctx, conv.ID)
	if err != nil {
		return ConversationWithMessages{}, err
	}

	return ConversationWithMessages{
		Conversation: conv,
		Messages:     msgs,
	}, nil
}

// ListConversations retrieves all conversations for a user in an organization.
func ListConversations(ctx context.Context, db *database.DB, userID, orgID uuid.UUID) ([]sqlc.Conversation, error) {
	return db.ListConversationsForUser(ctx, sqlc.ListConversationsForUserParams{
		UserID:         userID,
		OrganizationID: orgID,
	})
}

// StoreMessageParams contains the parameters for storing a message.
type StoreMessageParams struct {
	ConversationID uuid.UUID
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Content        string
	AiMessage      bool
}

// StoreMessage adds a message to a conversation, verifying ownership.
// Returns ErrConversationNotFound if conversation not found or not owned by user.
func StoreMessage(ctx context.Context, db *database.DB, params StoreMessageParams) (sqlc.ConversationMessage, error) {
	var msg sqlc.ConversationMessage

	err := db.WithTx(ctx, func(tx *database.DB) error {
		// Verify ownership
		_, err := tx.GetConversation(ctx, sqlc.GetConversationParams{
			ID:             params.ConversationID,
			UserID:         params.UserID,
			OrganizationID: params.OrganizationID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrConversationNotFound
			}
			return err
		}

		msg, err = tx.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{
			ConversationID: params.ConversationID,
			Content:        params.Content,
			AiMessage:      params.AiMessage,
		})
		if err != nil {
			return err
		}

		return tx.TouchConversation(ctx, params.ConversationID)
	})

	return msg, err
}

// DeleteConversation deletes a conversation, verifying ownership.
// Returns ErrConversationNotFound if not found or not owned by user.
func DeleteConversation(ctx context.Context, db *database.DB, id, userID, orgID uuid.UUID) error {
	return db.WithTx(ctx, func(tx *database.DB) error {
		// Verify ownership
		_, err := tx.GetConversation(ctx, sqlc.GetConversationParams{
			ID:             id,
			UserID:         userID,
			OrganizationID: orgID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrConversationNotFound
			}
			return err
		}

		return tx.DeleteConversation(ctx, id)
	})
}

// DeleteMessageParams contains the parameters for deleting a message.
type DeleteMessageParams struct {
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	UserID         uuid.UUID
	OrganizationID uuid.UUID
}

// DeleteMessage deletes a message from a conversation, verifying ownership.
// Returns ErrConversationNotFound if conversation not found or not owned.
// Returns ErrMessageNotFound if message not found or doesn't belong to conversation.
func DeleteMessage(ctx context.Context, db *database.DB, params DeleteMessageParams) error {
	return db.WithTx(ctx, func(tx *database.DB) error {
		// Verify conversation ownership
		_, err := tx.GetConversation(ctx, sqlc.GetConversationParams{
			ID:             params.ConversationID,
			UserID:         params.UserID,
			OrganizationID: params.OrganizationID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrConversationNotFound
			}
			return err
		}

		// Verify message belongs to conversation
		msg, err := tx.GetConversationMessage(ctx, params.MessageID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrMessageNotFound
			}
			return err
		}

		if msg.ConversationID != params.ConversationID {
			return ErrMessageNotFound
		}

		return tx.DeleteConversationMessage(ctx, params.MessageID)
	})
}

// generateTitle creates a title from the first 10 words of the content.
func generateTitle(content string) string {
	words := strings.Fields(content)
	if len(words) > 10 {
		return strings.Join(words[:10], " ") + "..."
	}
	return strings.Join(words, " ")
}
