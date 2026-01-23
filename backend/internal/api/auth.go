package api

import (
	"context"

	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid or expired token")
)

type contextKey string

const userContextKey contextKey = "user"

// User represents the authenticated user from a JWT token.
type User struct {
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Email          string
	Name           string
	Roles          []string
	IssuedAt       int64
	ExpiresAt      int64
}

// UserFromContext retrieves the authenticated user from context.
func UserFromContext(ctx context.Context) (*User, bool) {
	user, ok := ctx.Value(userContextKey).(*User)
	return user, ok
}

// NewUserContext returns a new context with the user attached.
func NewUserContext(ctx context.Context, user *User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}
