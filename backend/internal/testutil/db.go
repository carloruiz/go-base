package testutil

import (
	"context"
	"sync"
	"testing"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	testDSN = "postgres://test_webserver@localhost:26258/test_compliance_db?sslmode=disable"
)

var (
	sharedPool *pgxpool.Pool
	setupOnce  sync.Once
	setupErr   error
)

// TxMode controls whether the test uses a transaction.
type TxMode int

const (
	// AutoRollback wraps the test in a transaction that is rolled back on cleanup.
	AutoRollback TxMode = iota
	// NoTx uses the shared connection directly without a transaction.
	NoTx
)

// initSharedDB initializes the shared database connection and seeds fixtures once.
// Migrations are run separately via `make migrate-test-db` before tests start,
// so this function only connects and seeds fixtures.
func initSharedDB() {
	ctx := context.Background()

	// Connect to database
	pool, err := pgxpool.New(ctx, testDSN)
	if err != nil {
		setupErr = err
		return
	}
	sharedPool = pool

	// Seed fixtures (idempotent with ON CONFLICT DO NOTHING).
	// Multiple parallel test packages can safely call this.
	seedFixtures(ctx, pool)
}

// seedFixtures inserts the test fixture data.
// This function is idempotent - uses ON CONFLICT DO NOTHING so multiple
// parallel test packages can safely call it without race conditions.
// Tests use transaction rollback for isolation, so seed data persists.
func seedFixtures(ctx context.Context, pool *pgxpool.Pool) {
	// Seed organizations (idempotent)
	pool.Exec(ctx, `
		INSERT INTO organizations (id, name) VALUES
			($1, 'Acme Corp'),
			($2, 'Foobar Inc')
		ON CONFLICT (id) DO NOTHING
	`, TestOrgAcmeID, TestOrgFoobarID)

	TestOrgAcme = Organization{ID: TestOrgAcmeID, Name: "Acme Corp"}
	TestOrgFoobar = Organization{ID: TestOrgFoobarID, Name: "Foobar Inc"}

	// Seed users (idempotent)
	pool.Exec(ctx, `
		INSERT INTO users (id, email, name, sso_provider, sso_subject) VALUES
			($1, 'andrew@acme.test', 'Andrew', 'google', 'andrew-google-id'),
			($2, 'becky@foobar.test', 'Becky', 'okta', 'becky-okta-id')
		ON CONFLICT (id) DO NOTHING
	`, TestUserAndrewID, TestUserBeckyID)

	TestUserAndrew = User{
		ID:             TestUserAndrewID,
		Email:          "andrew@acme.test",
		Name:           "Andrew",
		OrganizationID: TestOrgAcmeID,
	}
	TestUserBecky = User{
		ID:             TestUserBeckyID,
		Email:          "becky@foobar.test",
		Name:           "Becky",
		OrganizationID: TestOrgFoobarID,
	}

	// Seed user_organizations (idempotent)
	pool.Exec(ctx, `
		INSERT INTO user_organizations (user_id, organization_id) VALUES
			($1, $2),
			($3, $4)
		ON CONFLICT (user_id, organization_id) DO NOTHING
	`, TestUserAndrewID, TestOrgAcmeID, TestUserBeckyID, TestOrgFoobarID)

	// Seed user_roles (idempotent)
	pool.Exec(ctx, `
		INSERT INTO user_roles (user_id, organization_id, role) VALUES
			($1, $2, 'admin'),
			($3, $4, 'member')
		ON CONFLICT (user_id, organization_id, role) DO NOTHING
	`, TestUserAndrewID, TestOrgAcmeID, TestUserBeckyID, TestOrgFoobarID)
}

// TestPool returns a database pool for testing.
// The mode parameter controls transaction behavior:
//   - AutoRollback: wraps in a transaction that rolls back on test cleanup (isolated)
//   - NoTx: uses the shared pool directly (changes persist)
//
// The shared pool and fixtures are initialized once (singleton pattern).
// When using AutoRollback, returns a pgx.Tx which implements database.Pool.
func TestPool(t *testing.T, mode TxMode) database.Pool {
	t.Helper()

	setupOnce.Do(initSharedDB)

	if setupErr != nil {
		t.Fatalf("failed to setup test database: %v", setupErr)
	}

	if mode == NoTx {
		return sharedPool
	}

	ctx := context.Background()

	// Start a transaction for this test
	tx, err := sharedPool.Begin(ctx)
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		tx.Rollback(ctx)
	})

	return tx
}

// TestContext returns a context suitable for testing.
func TestContext() context.Context {
	return context.Background()
}

// TestTx is a convenience type alias for pgx.Tx used in tests.
type TestTx = pgx.Tx
