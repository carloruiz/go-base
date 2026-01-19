package api

import (
	"context"
	"time"

	"github.com/carloruiz/compliance/internal/gen"
	"github.com/cockroachdb/errors"
	"github.com/golang-jwt/jwt/v5"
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

// SecurityHandler implements gen.SecurityHandler.
type SecurityHandler struct {
	jwtSecret []byte
}

// NewSecurityHandler creates a new security handler.
func NewSecurityHandler(jwtSecret []byte) *SecurityHandler {
	return &SecurityHandler{
		jwtSecret: jwtSecret,
	}
}

// HandleBearerAuth handles bearer token authentication.
// It validates the JWT and stores the decoded user in context.
// This interface is expected by ogen.
func (s *SecurityHandler) HandleBearerAuth(ctx context.Context, operationName gen.OperationName, t gen.BearerAuth) (context.Context, error) {
	user, err := s.parseAndValidateToken(t.Token)
	if err != nil {
		return nil, err
	}

	return context.WithValue(ctx, userContextKey, user), nil
}

// parseAndValidateToken parses and validates the JWT token.
func (s *SecurityHandler) parseAndValidateToken(tokenString string) (*User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	user := &User{}

	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return nil, errors.Wrap(ErrInvalidToken, "missing sub claim")
	}
	userID, err := uuid.Parse(sub)
	if err != nil {
		return nil, errors.Wrap(ErrInvalidToken, "sub is not a valid UUID")
	}
	user.UserID = userID

	orgIDStr, ok := claims["organization_id"].(string)
	if !ok || orgIDStr == "" {
		return nil, errors.Wrap(ErrInvalidToken, "missing organization_id claim")
	}
	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		return nil, errors.Wrap(ErrInvalidToken, "organization_id is not a valid UUID")
	}
	user.OrganizationID = orgID

	if email, ok := claims["email"].(string); ok {
		user.Email = email
	}

	if name, ok := claims["name"].(string); ok {
		user.Name = name
	}

	if roles, ok := claims["roles"].([]interface{}); ok {
		for _, r := range roles {
			if role, ok := r.(string); ok {
				user.Roles = append(user.Roles, role)
			}
		}
	}

	if iat, ok := claims["iat"].(float64); ok {
		user.IssuedAt = int64(iat)
	}

	if exp, ok := claims["exp"].(float64); ok {
		user.ExpiresAt = int64(exp)
	}

	if user.ExpiresAt > 0 && user.ExpiresAt < time.Now().Unix() {
		return nil, errors.Wrap(ErrInvalidToken, "token expired")
	}

	return user, nil
}

// UserFromContext retrieves the authenticated user from context.
func UserFromContext(ctx context.Context) (*User, bool) {
	user, ok := ctx.Value(userContextKey).(*User)
	return user, ok
}
