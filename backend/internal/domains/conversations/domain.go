package conversations

import (
	"context"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/carloruiz/compliance/internal/embedding"
	"github.com/carloruiz/compliance/internal/queue"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
)

// Domain handles conversation business logic.
type Domain struct {
	db       *database.DB
	queue    *queue.Queue
	embedder embedding.Embedder
}

// NewDomain creates a new conversation domain.
func NewDomain(db *database.DB, q *queue.Queue, embedder embedding.Embedder) *Domain {
	return &Domain{
		db:       db,
		queue:    q,
		embedder: embedder,
	}
}

// ConversationWithMessages holds a conversation and its messages.
type ConversationWithMessages struct {
	Conversation sqlc.Conversation
	Messages     []sqlc.ConversationMessage
}

// CreateParams contains the parameters for creating a new conversation.
type CreateParams struct {
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Content        string // First message content; title is generated from this
}

// CreateResult contains the result of creating a conversation.
type CreateResult struct {
	Conversation sqlc.Conversation
	Message      sqlc.ConversationMessage
}

// Create creates a new conversation with its first message in a transaction.
// Title is auto-generated from the first 10 words of the content.
// Enqueues embedding generation for the first message after the transaction commits.
func (d *Domain) Create(ctx context.Context, params CreateParams) (CreateResult, error) {
	var result CreateResult
	var err error

	result.Conversation, result.Message, err = Repo.CreateConversation(ctx, d.db, params.UserID, params.OrganizationID, params.Content)
	if err != nil {
		return result, err
	}

	// Enqueue AFTER transaction commits - d.db is pool, not tx
	if err := d.queue.Enqueue(ctx, &embedding.Task{
		Embedder:       d.embedder,
		DB:             d.db,
		MessageID:      result.Message.ID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Content:        params.Content,
	}); err != nil {
		return result, errors.Wrap(err, "failed to enqueue embedding")
	}

	return result, nil
}

// Get retrieves a conversation with all messages by ID, verifying ownership.
// Returns dbutil.ErrNotFound if not found or not owned by the user/org.
func (d *Domain) Get(ctx context.Context, id, userID, orgID uuid.UUID) (ConversationWithMessages, error) {
	conv, err := d.db.GetConversation(ctx, sqlc.GetConversationParams{
		ID:             id,
		UserID:         userID,
		OrganizationID: orgID,
	})
	if err != nil {
		return ConversationWithMessages{}, errors.WithStack(err)
	}

	// TODO: add single query to get conversation and messages.
	msgs, err := d.db.ListConversationMessages(ctx, conv.ID)
	if err != nil {
		return ConversationWithMessages{}, err
	}

	return ConversationWithMessages{
		Conversation: conv,
		Messages:     msgs,
	}, nil
}

// List retrieves all conversations for a user in an organization.
func (d *Domain) List(ctx context.Context, userID, orgID uuid.UUID) ([]sqlc.Conversation, error) {
	return d.db.ListConversationsForUser(ctx, sqlc.ListConversationsForUserParams{
		UserID:         userID,
		OrganizationID: orgID,
	})
}

// SendMessageParams contains the parameters for sending a message.
type SendMessageParams struct {
	ConversationID uuid.UUID
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Content        string
	AiMessage      bool
}

// SendMessage adds a message to a conversation, verifying ownership.
// Returns dbutil.ErrNotFound if conversation not found or not owned by user.
// Enqueues embedding generation for the message after the transaction commits.
func (d *Domain) SendMessage(ctx context.Context, params SendMessageParams) (sqlc.ConversationMessage, error) {
	var msg sqlc.ConversationMessage

	err := d.db.WithTx(ctx, func(tx *database.DB) error {
		// Verify ownership
		_, err := tx.GetConversation(ctx, sqlc.GetConversationParams{
			ID:             params.ConversationID,
			UserID:         params.UserID,
			OrganizationID: params.OrganizationID,
		})
		if err != nil {
			return errors.WithStack(err)
		}

		msg, err = tx.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{
			ConversationID: params.ConversationID,
			Content:        params.Content,
			AiMessage:      params.AiMessage,
		})
		if err != nil {
			return errors.WithStack(err)
		}

		return tx.TouchConversation(ctx, params.ConversationID)
	})
	if err != nil {
		return msg, err
	}

	if err := d.queue.Enqueue(ctx, &embedding.Task{
		Embedder:       d.embedder,
		DB:             d.db,
		MessageID:      msg.ID,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Content:        params.Content,
	}); err != nil {
		return msg, errors.Wrap(err, "failed to enqueue embedding")
	}

	return msg, nil
}

// DeleteConversation deletes a conversation, verifying ownership.
// Returns dbutil.ErrNotFound if not found or not owned by user.
func (d *Domain) DeleteConversation(ctx context.Context, id, userID, orgID uuid.UUID) error {
	return d.db.WithTx(ctx, func(tx *database.DB) error {
		// Verify ownership
		_, err := tx.GetConversation(ctx, sqlc.GetConversationParams{
			ID:             id,
			UserID:         userID,
			OrganizationID: orgID,
		})
		if err != nil {
			return errors.WithStack(err)
		}

		return errors.Wrap(tx.DeleteConversation(ctx, id), "failed to delete conversation")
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
// Returns dbutil.ErrNotFound if conversation not found or not owned.
// Returns dbutil.ErrNotFound if message not found or doesn't belong to conversation.
func (d *Domain) DeleteMessage(ctx context.Context, params DeleteMessageParams) error {
	return d.db.WithTx(ctx, func(tx *database.DB) error {
		// Verify conversation ownership
		_, err := tx.GetConversation(ctx, sqlc.GetConversationParams{
			ID:             params.ConversationID,
			UserID:         params.UserID,
			OrganizationID: params.OrganizationID,
		})
		if err != nil {
			return errors.WithStack(err)
		}

		// Verify message belongs to conversation
		msg, err := tx.GetConversationMessage(ctx, params.MessageID)
		if err != nil {
			return errors.WithStack(err)
		}

		if msg.ConversationID != params.ConversationID {
			// TODO: create a new type for this ErrNotAllowed
			return errors.New("message does not belong to conversation")
		}

		return tx.DeleteConversationMessage(ctx, params.MessageID)
	})
}
