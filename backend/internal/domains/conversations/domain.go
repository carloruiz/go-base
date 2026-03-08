package conversations

import (
	"context"
	"strings"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/dbutil"
	"github.com/carloruiz/compliance/internal/domains/conversations/sqlc"
	"github.com/carloruiz/compliance/internal/embedding"
	"github.com/carloruiz/compliance/internal/queue"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const innerSearchLimit = 20

// Domain handles conversation business logic.
type Domain struct {
	db       database.Pool
	queries  *sqlc.Queries
	queue    *queue.Queue
	embedder embedding.Embedder
}

// NewDomain creates a new conversation domain.
func NewDomain(pool database.Pool, q *queue.Queue, embedder embedding.Embedder) *Domain {
	return &Domain{
		db:       pool,
		queries:  sqlc.New(pool),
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

	err := database.WithTx(ctx, d.db, func(tx pgx.Tx) error {
		queriesTx := d.queries.WithTx(tx)

		var err error
		result.Conversation, err = queriesTx.CreateConversation(ctx, sqlc.CreateConversationParams{
			UserID:         params.UserID,
			OrganizationID: params.OrganizationID,
			Title:          generateTitle(params.Content),
		})
		if err != nil {
			return errors.Wrap(err, "failed to create conversation")
		}

		result.Message, err = queriesTx.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{
			ConversationID: result.Conversation.ID,
			Content:        params.Content,
			AiMessage:      false,
		})
		return errors.Wrap(err, "failed to create message")
	})
	if err != nil {
		return result, err
	}

	if err := d.enqueueEmbedding(ctx, result.Message.ID, params.UserID, params.OrganizationID, params.Content); err != nil {
		return result, err
	}

	return result, nil
}

// Get retrieves a conversation with all messages by ID, verifying ownership.
// Returns dbutil.ErrNotFound if not found or not owned by the user/org.
func (d *Domain) Get(ctx context.Context, id, userID, orgID uuid.UUID) (ConversationWithMessages, error) {
	conv, err := d.queries.GetConversation(ctx, sqlc.GetConversationParams{
		ID:             id,
		UserID:         userID,
		OrganizationID: orgID,
	})
	if err != nil {
		return ConversationWithMessages{}, errors.WithStack(err)
	}

	msgs, err := d.queries.ListConversationMessages(ctx, conv.ID)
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
	return d.queries.ListConversationsForUser(ctx, sqlc.ListConversationsForUserParams{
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

	err := database.WithTx(ctx, d.db, func(tx pgx.Tx) error {
		queriesTx := d.queries.WithTx(tx)

		if err := validateConversationOwnership(ctx, queriesTx, params.ConversationID, params.UserID, params.OrganizationID); err != nil {
			return err
		}

		var err error
		msg, err = queriesTx.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{
			ConversationID: params.ConversationID,
			Content:        params.Content,
			AiMessage:      params.AiMessage,
		})
		if err != nil {
			return errors.Wrap(err, "error creating conversation message")
		}

		return queriesTx.TouchConversation(ctx, params.ConversationID)
	})
	if err != nil {
		return msg, err
	}

	if err := d.enqueueEmbedding(ctx, msg.ID, params.UserID, params.OrganizationID, params.Content); err != nil {
		return msg, err
	}

	return msg, nil
}

// DeleteConversation deletes a conversation, verifying ownership.
// Returns dbutil.ErrNotFound if not found, ErrNotAllowed if not owned by user.
func (d *Domain) DeleteConversation(ctx context.Context, id, userID, orgID uuid.UUID) error {
	return database.WithTx(ctx, d.db, func(tx pgx.Tx) error {
		queriesTx := d.queries.WithTx(tx)

		if err := validateConversationOwnership(ctx, queriesTx, id, userID, orgID); err != nil {
			return err
		}

		if err := queriesTx.DeleteConversation(ctx, id); err != nil {
			return errors.Wrap(err, "error deleting conversation")
		}

		return nil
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
// Returns dbutil.ErrNotFound if conversation not found, ErrNotAllowed if not owned.
// Returns dbutil.ErrNotFound if message not found or doesn't belong to conversation.
func (d *Domain) DeleteMessage(ctx context.Context, params DeleteMessageParams) error {
	return database.WithTx(ctx, d.db, func(tx pgx.Tx) error {
		queriesTx := d.queries.WithTx(tx)

		if err := validateConversationOwnership(ctx, queriesTx, params.ConversationID, params.UserID, params.OrganizationID); err != nil {
			return err
		}

		msg, err := queriesTx.GetConversationMessage(ctx, params.MessageID)
		if err != nil {
			return errors.Wrap(err, "error getting message")
		}

		if msg.ConversationID != params.ConversationID {
			return dbutil.ErrNotAllowed
		}

		err = queriesTx.DeleteConversationMessage(ctx, params.MessageID)
		if err != nil {
			return errors.Wrap(err, "error deleting message")
		}

		return nil
	})
}

// SearchParams contains the parameters for searching conversations.
type SearchParams struct {
	Query          string
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Limit          int32
}

// SearchResult contains a matched message with its conversation and relevance score.
type SearchResult struct {
	Conversation sqlc.Conversation
	Message      sqlc.ConversationMessage
	Score        float64
}

// SearchConversations performs hybrid search (keyword + semantic) on conversation messages.
// Returns messages with their conversations, ranked by Reciprocal Rank Fusion score.
// TODO: Add minimum score threshold to filter out low-relevance results.
// TODO: Optimize DB round trips by joining messages and conversations in a single query.
func (d *Domain) SearchConversations(ctx context.Context, params SearchParams) ([]SearchResult, error) {
	if params.Limit <= 0 {
		return nil, errors.New("limit must be greater than zero")
	}

	embedding, err := d.embedder.EmbedText(ctx, params.Query)
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate embedding for query")
	}

	rows, err := d.queries.SearchMessages(ctx, sqlc.SearchMessagesParams{
		PlaintoTsquery: params.Query,
		Embedding:      embedding,
		UserID:         params.UserID,
		OrganizationID: params.OrganizationID,
		Limit:          innerSearchLimit,
		Limit_2:        params.Limit,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to search messages")
	}

	results := make([]SearchResult, 0, len(rows))
	for _, row := range rows {
		msg, err := d.queries.GetConversationMessage(ctx, row.MessageID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return nil, errors.Wrap(err, "failed to get message")
		}

		conv, err := d.queries.GetConversationByID(ctx, msg.ConversationID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return nil, errors.Wrap(err, "failed to get conversation")
		}

		results = append(results, SearchResult{
			Conversation: conv,
			Message:      msg,
			Score:        float64(row.RrfScore),
		})
	}
	return results, nil
}

// generateTitle creates a title from the first 10 words of the content.
func generateTitle(content string) string {
	words := strings.Fields(content)
	if len(words) > 10 {
		return strings.Join(words[:10], " ") + "..."
	}
	return strings.Join(words, " ")
}

// validateConversationOwnership checks if a conversation exists and belongs to the user/org.
func validateConversationOwnership(ctx context.Context, queries *sqlc.Queries, id, userID, orgID uuid.UUID) error {
	conv, err := queries.GetConversationByID(ctx, id)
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

// enqueueEmbedding queues a task to generate and store an embedding for a message.
func (d *Domain) enqueueEmbedding(ctx context.Context, messageID, userID, orgID uuid.UUID, content string) error {
	return d.queue.Enqueue(ctx, "generate_message_embedding", func(ctx context.Context) error {
		vector, err := d.embedder.EmbedText(ctx, content)
		if err != nil {
			return errors.Wrap(err, "failed to generate embedding")
		}

		err = d.queries.UpsertConversationMessageVector(ctx, sqlc.UpsertConversationMessageVectorParams{
			MessageID:      messageID,
			UserID:         userID,
			OrganizationID: orgID,
			ToTsvector:     []byte(content),
			Embedding:      vector,
		})
		if err != nil {
			return errors.Wrap(err, "failed to store embedding")
		}

		return nil
	})
}
