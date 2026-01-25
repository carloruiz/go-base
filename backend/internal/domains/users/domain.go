package users

import (
	"context"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/google/uuid"
)

// Domain handles user business logic.
type Domain struct {
	db *database.DB
}

// NewDomain creates a new users domain.
func NewDomain(db *database.DB) *Domain {
	return &Domain{db: db}
}

// CreateParams contains the parameters for creating a new user.
type CreateParams struct {
	Email          string
	Name           string
	SSOProvider    ssoProvider
	SSOSubject     string
	OrganizationID uuid.UUID
}

// Create creates a new user with organization membership and admin role.
func (d *Domain) Create(ctx context.Context, params CreateParams) (sqlc.User, error) {
	return Repo.CreateUser(ctx, d.db, CreateUserParams{
		Email:          params.Email,
		Name:           params.Name,
		SSOProvider:    params.SSOProvider,
		SSOSubject:     params.SSOSubject,
		OrganizationID: params.OrganizationID,
	})
}
