package api

import (
	"context"

	"github.com/carloruiz/compliance/internal/database/repo"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/carloruiz/compliance/internal/gen"
	"github.com/cockroachdb/errors"
)

// CreateConversation implements gen.Handler.
func (h *Handler) CreateConversation(ctx context.Context, req *gen.CreateConversationRequest) (gen.CreateConversationRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrorResponse{
			Error:   "unauthorized",
			Message: "missing or invalid token",
		}, nil
	}

	result, err := repo.CreateConversation(ctx, h.db, repo.CreateConversationParams{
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
		return &gen.ErrorResponse{
			Error:   "unauthorized",
			Message: "missing or invalid token",
		}, nil
	}

	convs, err := repo.ListConversations(ctx, h.db, user.UserID, user.OrganizationID)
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
		return &gen.GetConversationUnauthorized{
			Error:   "unauthorized",
			Message: "missing or invalid token",
		}, nil
	}

	conv, err := repo.GetConversation(ctx, h.db, params.ConversationId, user.UserID, user.OrganizationID)
	if err != nil {
		if errors.Is(err, repo.ErrConversationNotFound) {
			return &gen.GetConversationNotFound{
				Error:   "not_found",
				Message: "conversation not found",
			}, nil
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
		return &gen.ErrorResponse{
			Error:   "unauthorized",
			Message: "missing or invalid token",
		}, nil
	}

	// TODO: Implement search using SearchMessages query
	// This requires:
	// 1. Generating embedding for params.Q using embedding service
	// 2. Calling SearchMessages with query, embedding, userID, orgID, limit
	// 3. Fetching full conversation and message objects for each result
	_ = user
	_ = params.Q
	_ = params.Limit

	return &gen.SearchConversationsResponse{
		Results: []gen.SearchResult{},
	}, nil
}

// SendMessage implements gen.Handler.
func (h *Handler) SendMessage(ctx context.Context, req *gen.SendMessageRequest, params gen.SendMessageParams) (gen.SendMessageRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.SendMessageUnauthorized{
			Error:   "unauthorized",
			Message: "missing or invalid token",
		}, nil
	}

	msg, err := repo.StoreMessage(ctx, h.db, repo.StoreMessageParams{
		ConversationID: params.ConversationId,
		UserID:         user.UserID,
		OrganizationID: user.OrganizationID,
		Content:        req.Content,
		AiMessage:      false,
	})
	if err != nil {
		if errors.Is(err, repo.ErrConversationNotFound) {
			return &gen.SendMessageNotFound{
				Error:   "not_found",
				Message: "conversation not found",
			}, nil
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
		return &gen.DeleteConversationUnauthorized{
			Error:   "unauthorized",
			Message: "missing or invalid token",
		}, nil
	}

	err := repo.DeleteConversation(ctx, h.db, params.ConversationId, user.UserID, user.OrganizationID)
	if err != nil {
		if errors.Is(err, repo.ErrConversationNotFound) {
			return &gen.DeleteConversationNotFound{
				Error:   "not_found",
				Message: "conversation not found",
			}, nil
		}
		return nil, err
	}

	return &gen.DeleteConversationNoContent{}, nil
}

// DeleteMessage implements gen.Handler.
func (h *Handler) DeleteMessage(ctx context.Context, params gen.DeleteMessageParams) (gen.DeleteMessageRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.DeleteMessageUnauthorized{
			Error:   "unauthorized",
			Message: "missing or invalid token",
		}, nil
	}

	err := repo.DeleteMessage(ctx, h.db, repo.DeleteMessageParams{
		ConversationID: params.ConversationId,
		MessageID:      params.MessageId,
		UserID:         user.UserID,
		OrganizationID: user.OrganizationID,
	})
	if err != nil {
		if errors.Is(err, repo.ErrConversationNotFound) {
			return &gen.DeleteMessageNotFound{
				Error:   "not_found",
				Message: "conversation not found",
			}, nil
		}
		if errors.Is(err, repo.ErrMessageNotFound) {
			return &gen.DeleteMessageNotFound{
				Error:   "not_found",
				Message: "message not found",
			}, nil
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
