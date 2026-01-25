package api

import (
	"context"

	"github.com/carloruiz/compliance/internal/domains/conversations"
	"github.com/carloruiz/compliance/internal/gen"
	"github.com/carloruiz/compliance/internal/health"
)

// Handler implements the generated gen.Handler interface.
type Handler struct {
	conversations *conversations.Domain
}

// NewHandler creates a new API handler.
func NewHandler(convDomain *conversations.Domain) *Handler {
	return &Handler{
		conversations: convDomain,
	}
}

// Health implements gen.Handler.
func (h *Handler) Health(ctx context.Context) (gen.HealthRes, error) {
	if err := health.HealthCheck(); err != nil {
		return &gen.HealthServiceUnavailable{
			Status: "shutting_down",
		}, nil
	}

	return &gen.HealthOK{
		Status: "ok",
	}, nil
}

// Whoami implements gen.Handler.
func (h *Handler) Whoami(ctx context.Context) (gen.WhoamiRes, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return &gen.ErrUnauthorized{Message: "missing or invalid token"}, nil
	}

	return &gen.WhoamiResponse{
		UserID:    user.UserID.String(),
		Email:     user.Email,
		Name:      gen.NewOptString(user.Name),
		Roles:     user.Roles,
		IssuedAt:  gen.NewOptInt64(user.IssuedAt),
		ExpiresAt: gen.NewOptInt64(user.ExpiresAt),
	}, nil
}
