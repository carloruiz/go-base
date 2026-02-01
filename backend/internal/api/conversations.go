package api

import (
	"context"

	"github.com/carloruiz/compliance/internal/dbutil"
	"github.com/carloruiz/compliance/internal/domains/conversations"
	"github.com/carloruiz/compliance/internal/domains/conversations/sqlc"
	"github.com/carloruiz/compliance/internal/gen"
	"github.com/cockroachdb/errors"
)

const maxSearchLimit = 10

// CreateConversation implements gen.Handler.
func (h *Handler) CreateConversation(ctx context.Context, req *gen.CreateConversationRequest) (gen.CreateConversationRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrUnauthorized{Message: "missing or invalid token"}, nil
	}

	result, err := h.conversations.Create(ctx, conversations.CreateParams{
		UserID:         user.UserID,
		OrganizationID: user.OrganizationID,
		Content:        req.Content,
	})
	if err != nil {
		return nil, err
	}

	return &gen.ConversationWithMessages{
		ID:        result.Conversation.ID,
		Title:     result.Conversation.Title,
		Messages:  []gen.Message{sqlcMessageToGen(result.Message)},
		CreatedAt: result.Conversation.CreatedAt.Time,
		UpdatedAt: result.Conversation.UpdatedAt.Time,
	}, nil
}

// ListConversations implements gen.Handler.
func (h *Handler) ListConversations(ctx context.Context) (gen.ListConversationsRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrUnauthorized{Message: "missing or invalid token"}, nil
	}

	convs, err := h.conversations.List(ctx, user.UserID, user.OrganizationID)
	if err != nil {
		return nil, err
	}

	result := make([]gen.Conversation, len(convs))
	for i, c := range convs {
		result[i] = sqlcConversationToGen(c)
	}

	return &gen.ListConversationsResponse{
		Conversations: result,
	}, nil
}

// GetConversation implements gen.Handler.
func (h *Handler) GetConversation(ctx context.Context, params gen.GetConversationParams) (gen.GetConversationRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrUnauthorized{Message: "missing or invalid token"}, nil
	}

	conv, err := h.conversations.Get(ctx, params.ConversationId, user.UserID, user.OrganizationID)
	if err != nil {
		if errors.Is(err, dbutil.ErrNotFound) {
			return &gen.ErrNotFound{Message: "conversation not found"}, nil
		}
		return nil, err
	}

	messages := make([]gen.Message, len(conv.Messages))
	for i, m := range conv.Messages {
		messages[i] = sqlcMessageToGen(m)
	}

	return &gen.ConversationWithMessages{
		ID:        conv.Conversation.ID,
		Title:     conv.Conversation.Title,
		Messages:  messages,
		CreatedAt: conv.Conversation.CreatedAt.Time,
		UpdatedAt: conv.Conversation.UpdatedAt.Time,
	}, nil
}

// SearchConversations implements gen.Handler.
func (h *Handler) SearchConversations(ctx context.Context, params gen.SearchConversationsParams) (gen.SearchConversationsRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrUnauthorized{Message: "missing or invalid token"}, nil
	}

	if params.Limit > maxSearchLimit {
		return &gen.ErrBadRequest{Message: "limit exceeds maximum of 10"}, nil
	}

	results, err := h.conversations.SearchConversations(ctx, conversations.SearchParams{
		Query:          params.Q,
		UserID:         user.UserID,
		OrganizationID: user.OrganizationID,
		Limit:          int32(params.Limit),
	})
	if err != nil {
		return nil, err
	}

	searchResults := make([]gen.SearchResult, len(results))
	for i, r := range results {
		searchResults[i] = gen.SearchResult{
			Conversation: sqlcConversationToGen(r.Conversation),
			Message:      sqlcMessageToGen(r.Message),
			Score:        r.Score,
		}
	}

	return &gen.SearchConversationsResponse{
		Results: searchResults,
	}, nil
}

// SendMessage implements gen.Handler.
func (h *Handler) SendMessage(ctx context.Context, req *gen.SendMessageRequest, params gen.SendMessageParams) (gen.SendMessageRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrUnauthorized{Message: "missing or invalid token"}, nil
	}

	msg, err := h.conversations.SendMessage(ctx, conversations.SendMessageParams{
		ConversationID: params.ConversationId,
		UserID:         user.UserID,
		OrganizationID: user.OrganizationID,
		Content:        req.Content,
		AiMessage:      false,
	})
	if err != nil {
		if errors.Is(err, dbutil.ErrNotFound) {
			return &gen.ErrNotFound{Message: "conversation not found"}, nil
		}
		return nil, err
	}

	result := sqlcMessageToGen(msg)
	return &result, nil
}

// DeleteConversation implements gen.Handler.
func (h *Handler) DeleteConversation(ctx context.Context, params gen.DeleteConversationParams) (gen.DeleteConversationRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrUnauthorized{Message: "missing or invalid token"}, nil
	}

	err := h.conversations.DeleteConversation(ctx, params.ConversationId, user.UserID, user.OrganizationID)
	if err != nil {
		if errors.Is(err, dbutil.ErrNotFound) {
			return &gen.ErrNotFound{Message: "conversation not found"}, nil
		}
		return nil, err
	}

	return &gen.DeleteConversationNoContent{}, nil
}

// DeleteMessage implements gen.Handler.
func (h *Handler) DeleteMessage(ctx context.Context, params gen.DeleteMessageParams) (gen.DeleteMessageRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrUnauthorized{Message: "missing or invalid token"}, nil
	}

	err := h.conversations.DeleteMessage(ctx, conversations.DeleteMessageParams{
		ConversationID: params.ConversationId,
		MessageID:      params.MessageId,
		UserID:         user.UserID,
		OrganizationID: user.OrganizationID,
	})
	if err != nil {
		if errors.Is(err, dbutil.ErrNotFound) {
			return &gen.ErrNotFound{Message: "message not found"}, nil
		}
		return nil, err
	}

	return &gen.DeleteMessageNoContent{}, nil
}

// sqlcConversationToGen converts a sqlc.Conversation to gen.Conversation.
func sqlcConversationToGen(c sqlc.Conversation) gen.Conversation {
	return gen.Conversation{
		ID:        c.ID,
		Title:     c.Title,
		CreatedAt: c.CreatedAt.Time,
		UpdatedAt: c.UpdatedAt.Time,
	}
}

// sqlcMessageToGen converts a sqlc.ConversationMessage to gen.Message.
func sqlcMessageToGen(m sqlc.ConversationMessage) gen.Message {
	return gen.Message{
		ID:        m.ID,
		Content:   m.Content,
		AiMessage: m.AiMessage,
		CreatedAt: m.CreatedAt.Time,
	}
}
