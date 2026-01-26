package users

import (
	"context"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
)

// repo provides database operations for users.
type repo struct{}

// Repo is the singleton instance for user repository operations.
var Repo repo

type CreateUserParams struct {
	Email          string
	Name           string
	SSOProvider    ssoProvider
	SSOSubject     string
	OrganizationID uuid.UUID
}

func (repo) CreateUser(ctx context.Context, db *database.DB, params CreateUserParams) (sqlc.User, error) {
	var user sqlc.User

	err := db.WithTx(ctx, func(tx *database.DB) error {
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
