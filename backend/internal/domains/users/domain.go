package users

import (
	"context"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/domains/users/sqlc"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
)

// Domain handles user business logic.
type Domain struct {
	pool database.Pool
	q    *sqlc.Queries
}

// NewDomain creates a new users domain.
func NewDomain(pool database.Pool) *Domain {
	return &Domain{
		pool: pool,
		q:    sqlc.New(pool),
	}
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

	err := database.WithTx(ctx, d.pool, d.q, func(q *sqlc.Queries) error {
		var err error
		user, err = q.CreateUser(ctx, sqlc.CreateUserParams{
			Email:       params.Email,
			Name:        params.Name,
			SsoProvider: string(params.SSOProvider),
			SsoSubject:  params.SSOSubject,
		})
		if err != nil {
			return errors.Wrap(err, "failed to create user")
		}

		err = q.AddUserToOrganization(ctx, sqlc.AddUserToOrganizationParams{
			UserID:         user.ID,
			OrganizationID: params.OrganizationID,
		})
		if err != nil {
			return errors.Wrap(err, "failed to add user to organization")
		}

		_, err = q.AddUserRole(ctx, sqlc.AddUserRoleParams{
			UserID:         user.ID,
			OrganizationID: params.OrganizationID,
			Role:           string(RoleAdmin),
		})
		return errors.Wrap(err, "failed to add user role")
	})

	return user, err
}
