package users

import (
	"context"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/cockroachdb/errors"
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
	var user sqlc.User

	err := d.db.WithTx(ctx, func(tx *database.DB) error {
		var err error
		user, err = tx.CreateUser(ctx, sqlc.CreateUserParams{
			Email:       params.Email,
			Name:        params.Name,
			SsoProvider: string(params.SSOProvider),
			SsoSubject:  params.SSOSubject,
		})
		if err != nil {
			return errors.Wrap(err, "failed to create user")
		}

		err = tx.AddUserToOrganization(ctx, sqlc.AddUserToOrganizationParams{
			UserID:         user.ID,
			OrganizationID: params.OrganizationID,
		})
		if err != nil {
			return errors.Wrap(err, "failed to add user to organization")
		}

		_, err = tx.AddUserRole(ctx, sqlc.AddUserRoleParams{
			UserID:         user.ID,
			OrganizationID: params.OrganizationID,
			Role:           string(RoleAdmin),
		})
		return errors.Wrap(err, "failed to add user role")
	})

	return user, err
}
