package users_test

import (
	"testing"

	"github.com/carloruiz/compliance/internal/domains/users"
	"github.com/carloruiz/compliance/internal/domains/users/sqlc"
	"github.com/carloruiz/compliance/internal/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDomain_Create(t *testing.T) {
	ctx := testutil.TestContext()
	pool := testutil.TestPool(t, testutil.AutoRollback)
	domain := users.NewDomain(pool)

	ssoProvider, err := users.SSOProvider("google")
	require.NoError(t, err)

	user, err := domain.Create(ctx, users.CreateParams{
		Email:          "charlie@acme.test",
		Name:           "Charlie",
		SSOProvider:    ssoProvider,
		SSOSubject:     "charlie-google-id",
		OrganizationID: testutil.TestOrgAcme.ID,
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, user.ID)
	assert.Equal(t, "charlie@acme.test", user.Email)
	assert.Equal(t, "Charlie", user.Name)
	assert.Equal(t, "google", user.SsoProvider)
	assert.Equal(t, "charlie-google-id", user.SsoSubject)

	// Verify user is in organization
	q := sqlc.New(pool)
	isMember, err := q.IsUserInOrganization(ctx, sqlc.IsUserInOrganizationParams{
		UserID:         user.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})
	require.NoError(t, err)
	assert.True(t, isMember)

	// Verify user has admin role
	roles, err := q.ListUserRoles(ctx, sqlc.ListUserRolesParams{
		UserID:         user.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})
	require.NoError(t, err)
	assert.Len(t, roles, 1)
	assert.Equal(t, "admin", roles[0].Role)
}

func TestDomain_Create_Errors(t *testing.T) {
	tests := []struct {
		name    string
		params  users.CreateParams
		wantErr string
	}{
		{
			name: "duplicate email",
			params: users.CreateParams{
				Email:          "andrew@acme.test", // TestUserAndrew already exists
				Name:           "Andrew Duplicate",
				SSOProvider:    users.SSOProviderGoogle,
				SSOSubject:     "andrew-dup-id",
				OrganizationID: testutil.TestOrgAcme.ID,
			},
			wantErr: "users_email_key",
		},
		{
			name: "duplicate SSO subject",
			params: users.CreateParams{
				Email:          "different@acme.test",
				Name:           "Different User",
				SSOProvider:    users.SSOProviderGoogle,
				SSOSubject:     "andrew-google-id", // TestUserAndrew has this
				OrganizationID: testutil.TestOrgAcme.ID,
			},
			wantErr: "users_sso_provider_sso_subject_key",
		},
		{
			name: "non-existent organization",
			params: users.CreateParams{
				Email:          "orphan@nowhere.test",
				Name:           "Orphan User",
				SSOProvider:    users.SSOProviderGoogle,
				SSOSubject:     "orphan-id",
				OrganizationID: uuid.New(),
			},
			wantErr: "user_organizations_organization_id_fkey",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testutil.TestContext()
			pool := testutil.TestPool(t, testutil.AutoRollback)
			domain := users.NewDomain(pool)

			_, err := domain.Create(ctx, tt.params)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}
