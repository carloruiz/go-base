# Claude Instructions for Compliance Backend

## Database

### Adding a New Table

Follow these three steps:

#### Step 1: Create Migration

```bash
make migration name=conversations
```

Creates `db/migrations/YYYYMMDDHHmmss_conversations.up.sql` and `.down.sql`.

**Migrations must be idempotent.** Use `IF NOT EXISTS` / `IF EXISTS`:

```sql
-- db/migrations/20260118212437_conversations.up.sql
CREATE TABLE IF NOT EXISTS conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    title TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_conversations_user_id ON conversations(user_id);
CREATE INDEX IF NOT EXISTS idx_conversations_organization_id ON conversations(organization_id);

-- db/migrations/20260118212437_conversations.down.sql
DROP TABLE IF EXISTS conversations;
```

Migrations run automatically on server startup via `database.Migrate()`.

#### Step 2: Create sqlc Queries

Add queries to `db/queries/<table>.sql`, then run `make generate`:

```sql
-- db/queries/conversations.sql

-- name: CreateConversation :one
INSERT INTO conversations (user_id, organization_id, title)
VALUES ($1, $2, $3)
RETURNING id, user_id, organization_id, title, created_at, updated_at;

-- name: GetConversation :one
SELECT id, user_id, organization_id, title, created_at, updated_at
FROM conversations
WHERE id = $1 AND user_id = $2 AND organization_id = $3;

-- name: ListConversationsForUser :many
SELECT id, user_id, organization_id, title, created_at, updated_at
FROM conversations
WHERE user_id = $1 AND organization_id = $2
ORDER BY updated_at DESC;

-- name: DeleteConversation :exec
DELETE FROM conversations WHERE id = $1;
```

```bash
make generate  # generates Go code in internal/database/sqlc/
```

**Critical rules:**
- NEVER use `SELECT *` - always list columns explicitly
- Use `sqlc.embed()` for JOINs that return the original struct type:
  ```sql
  -- name: ListUsersInOrganization :many
  SELECT sqlc.embed(u)
  FROM users u
  JOIN user_organizations uo ON u.id = uo.user_id
  WHERE uo.organization_id = $1;
  ```

sqlc config is in `db/sqlc.yaml`. UUIDs use `github.com/google/uuid.UUID`.

#### Step 3: Create Domain

Create a domain in `internal/domains/<domain>/domain.go` for business logic:
- Multi-query transactions
- Business logic (ownership checks, derived fields)
- Non-DB orchestration (queue, external APIs)
- Custom error types

**Domain uses `*database.DB` directly** - no separate Repo layer. Use unexported helper functions for reusable DB logic.

**Example** (see `internal/domains/conversations/domain.go`):

```go
package conversations

// Domain handles conversation business logic.
type Domain struct {
    db       *database.DB
    queue    *queue.Queue
    embedder embedding.Embedder
}

func NewDomain(db *database.DB, q *queue.Queue, embedder embedding.Embedder) *Domain {
    return &Domain{db: db, queue: q, embedder: embedder}
}

// Create creates a conversation with first message in a transaction.
func (d *Domain) Create(ctx context.Context, params CreateParams) (CreateResult, error) {
    var result CreateResult

    err := d.db.WithTx(ctx, func(tx *database.DB) error {
        var err error
        result.Conversation, err = tx.CreateConversation(ctx, sqlc.CreateConversationParams{...})
        if err != nil {
            return errors.Wrap(err, "failed to create conversation")
        }

        result.Message, err = tx.CreateConversationMessage(ctx, sqlc.CreateConversationMessageParams{...})
        return errors.Wrap(err, "failed to create message")
    })

    // Non-DB orchestration after transaction commits
    if err := d.queue.Enqueue(ctx, &Task{...}); err != nil {
        return result, errors.Wrap(err, "failed to enqueue")
    }

    return result, nil
}

// Simple operations use sqlc directly
func (d *Domain) List(ctx context.Context, userID, orgID uuid.UUID) ([]sqlc.Conversation, error) {
    return d.db.ListConversationsForUser(ctx, sqlc.ListConversationsForUserParams{...})
}

// Reusable DB logic as unexported helpers
func validateConversationOwnership(ctx context.Context, db *database.DB, id, userID, orgID uuid.UUID) error {
    conv, err := db.GetConversationByID(ctx, id)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return errors.WithStack(dbutil.ErrNotFound)
        }
        return errors.WithStack(err)
    }
    if conv.UserID != userID || conv.OrganizationID != orgID {
        return errors.WithStack(dbutil.ErrNotAllowed)
    }
    return nil
}
```

### Transaction Handling

Use `db.WithTx` to wrap multiple queries in a transaction:

```go
func (d *Domain) Create(ctx context.Context, params CreateParams) (sqlc.User, error) {
    var user sqlc.User
    err := d.db.WithTx(ctx, func(tx *database.DB) error {
        // use tx, not d.db, inside this function
        user, err = tx.CreateUser(ctx, ...)
        return err
    })
    return user, err
}
```

`WithTx` is idempotent - if already in a transaction, it reuses it.

### Closed Enum Pattern

For fields with a fixed set of values, use unexported types with exported constants:

```go
// unexported type
type ssoProvider string

// exported constants
const (
    SSOProviderGoogle ssoProvider = "google"
    SSOProviderOkta   ssoProvider = "okta"
)

// constructor validates input
func SSOProvider(s string) (ssoProvider, error) {
    switch ssoProvider(s) {
    case SSOProviderGoogle, SSOProviderOkta:
        return ssoProvider(s), nil
    default:
        return "", fmt.Errorf("invalid SSO provider: %s", s)
    }
}
```

See `internal/database/repo/sso_provider.go` and `internal/database/repo/role.go`.

### Domain Tests

Create tests in `internal/domains/<domain>/domain_test.go`. Use the hybrid approach: separate functions for success cases, table-driven for error cases.

See `internal/domains/users/domain_test.go` for an example.

### Code Generation

```bash
make generate  # runs ogen (OpenAPI) and sqlc
```

## Error Handling

Use `github.com/cockroachdb/errors` for all error handling.

### Boundary Packages (Third-Party Interfaces)

Packages that interface with external APIs or libraries **MUST** wrap all returned errors with stack traces. This includes:
- `internal/database` - PostgreSQL via pgx
- `internal/embedding` - Gemini API
- `internal/queue` - Background job processing
- Any package calling external HTTP APIs

Use `errors.Wrap(err, "message")` to add context, or `errors.WithStack(err)` to preserve the original error:

```go
// Wrapping with context
result, err := externalAPI.Call(ctx, params)
if err != nil {
    return errors.Wrap(err, "failed to call external API")
}

// Preserving original error (e.g., for sentinel errors)
if err != nil {
    return errors.WithStack(err)
}
```

### Internal Packages (Callers)

Packages calling other internal packages can **assume errors are already wrapped** with stack traces. Do not re-wrap:

```go
// Good - just return the error
user, err := d.repo.CreateUser(ctx, params)
if err != nil {
    return err
}

// Good - add context without re-wrapping the stack
user, err := d.repo.CreateUser(ctx, params)
if err != nil {
    return errors.WithMessage(err, "while creating admin user")
}

// Bad - double-wrapping creates duplicate stack traces
if err != nil {
    return errors.Wrap(err, "failed to create user")  // Don't do this
}
```

Use `errors.WithMessage(err, "context")` when you need to add context without adding another stack trace.

## Secrets

Secrets are stored in GCP Secret Manager and managed via admin-cli.

**Environments:** `global`, `development`, `production`

Global secrets are loaded first, then environment-specific secrets override them.

```bash
# Set a secret
admin-cli secrets set jwt_secret "my-secret-value" --env=production

# Get a secret
admin-cli secrets get jwt_secret --env=production

# Dump all secrets for an environment
admin-cli secrets dump --env=production
```

Secrets are stored as YAML and merged into config at runtime. Secret keys must match config struct field names (mapstructure tags).

## Server Config

### Adding a Config Field

1. Add field to `Config` struct in `internal/config/config.go`:
   ```go
   type Config struct {
       // ... existing fields
       NewField string `mapstructure:"new_field"`
   }
   ```

2. Add default value to `config/base.yaml`:
   ```yaml
   new_field: "default_value"
   ```

3. Optionally override per environment in `config/development.yaml` or `config/production.yaml`

4. For secrets, use admin-cli to set in GCP Secret Manager (see Secrets section)

**Config precedence (lowest to highest):**
1. `config/base.yaml`
2. `config/<env>.yaml`
3. GCP Secret Manager (global)
4. GCP Secret Manager (env-specific)
5. Environment variables

Nested config uses underscore separator in env vars: `DATABASE_HOST`, `DATABASE_PORT`

## Server Methods (API Endpoints)

### Adding a New Endpoint

1. Define in `api/openapi.yaml`:
   ```yaml
   paths:
     /users:
       get:
         operationId: listUsers
         summary: List all users
         tags:
           - Users
         security:
           - bearerAuth: []
         responses:
           "200":
             description: Success
             content:
               application/json:
                 schema:
                   $ref: "#/components/schemas/ListUsersResponse"

   components:
     schemas:
       ListUsersResponse:
         type: object
         required:
           - users
         properties:
           users:
             type: array
             items:
               $ref: "#/components/schemas/User"
   ```

2. Run `make generate` - creates types and interface in `internal/gen/`

3. Implement handler method in `internal/api/handler.go`:
   ```go
   func (h *Handler) ListUsers(ctx context.Context) (gen.ListUsersRes, error) {
       // implementation
       return &gen.ListUsersResponse{Users: users}, nil
   }
   ```

The Handler struct must implement all methods in `gen.Handler` interface.

## Observability

### Logging

Use the `logging` package with context:

```go
import "github.com/carloruiz/compliance/internal/logging"

logging.Debugf(ctx, "debug message: %s", value)
logging.Infof(ctx, "info message: %s", value)
logging.Warnf(ctx, "warning message: %s", value)
logging.Errorf(ctx, "error message: %s", value)
logging.Fatalf(ctx, "fatal message: %s", value)  // exits process
```

Always pass context - it carries request-scoped fields (trace ID, user ID, etc).

### Metrics

Metrics use OpenTelemetry and are exported to the configured OTLP endpoint (Datadog).

**Naming convention:** `<service>.<module>.<metric_name>`

The service prefix is configured via `metrics_prefix` in config (default: "compliance").

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/metric"
)

var meter = otel.Meter("github.com/carloruiz/compliance/<module>")

// Counter
var requestCounter, _ = meter.Int64Counter(
    "compliance.module.requests_total",
    metric.WithDescription("Total requests"),
)

// Histogram
var latencyHistogram, _ = meter.Float64Histogram(
    "compliance.module.latency_ms",
    metric.WithDescription("Latency in milliseconds"),
)

// Usage
requestCounter.Add(ctx, 1, metric.WithAttributes(...))
latencyHistogram.Record(ctx, 42.5, metric.WithAttributes(...))
```

## Testing

### Running Tests

```bash
make test  # Cleans test DB and runs all tests
```

### Test Database Setup

Use `testutil.TestDB` to get a database connection for tests:

```go
func TestSomething(t *testing.T) {
    ctx := testutil.TestContext()
    db := testutil.TestDB(t, testutil.AutoRollback)

    // test code...
}
```

**Transaction modes:**
- `testutil.AutoRollback` - Wraps test in a transaction that rolls back on cleanup (isolated, recommended)
- `testutil.NoTx` - Uses shared connection directly (changes persist, use sparingly)

### Test Structure: Hybrid Approach

Use a **hybrid approach**: for some tests use separate functions, for others use table-driven.

**When to use table-driven:**
- Multiple cases with identical structure (same setup, same assertion pattern)
- Testing the same function with varied inputs
- Error cases that all follow the same pattern

**When to use separate functions:**
- Success cases with detailed assertions
- Cases requiring different setup or verification logic
- Complex scenarios that don't fit a table format

**Example** (see `internal/domains/users/domain_test.go`):

```go
// Success case - separate function with detailed assertions
func TestDomain_Create(t *testing.T) {
    ctx := testutil.TestContext()
    db := testutil.TestDB(t, testutil.AutoRollback)
    domain := users.NewDomain(db)

    user, err := domain.Create(ctx, users.CreateParams{
        Email:          "charlie@acme.test",
        Name:           "Charlie",
        SSOProvider:    users.SSOProviderGoogle,  // Use constants, not constructors
        SSOSubject:     "charlie-google-id",
        OrganizationID: testutil.TestOrgAcme.ID,
    })

    require.NoError(t, err)
    assert.NotEqual(t, uuid.Nil, user.ID)
    assert.Equal(t, "charlie@acme.test", user.Email)

    // Verify side effects (org membership, roles, etc.)
    isMember, err := db.IsUserInOrganization(ctx, ...)
    require.NoError(t, err)
    assert.True(t, isMember)
}

// Error cases - table-driven with expected error validation
func TestDomain_Create_Errors(t *testing.T) {
    tests := []struct {
        name    string
        params  users.CreateParams
        wantErr string  // Validate error contains expected message
    }{
        {
            name: "duplicate email",
            params: users.CreateParams{
                Email:          "andrew@acme.test",  // Already exists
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
                SSOSubject:     "andrew-google-id",  // Already exists
                OrganizationID: testutil.TestOrgAcme.ID,
            },
            wantErr: "users_sso_provider_sso_subject_key",
        },
        // ... more error cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ctx := testutil.TestContext()
            db := testutil.TestDB(t, testutil.AutoRollback)  // Each subtest gets own transaction
            domain := users.NewDomain(db)

            _, err := domain.Create(ctx, tt.params)
            require.Error(t, err)
            assert.Contains(t, err.Error(), tt.wantErr)
        })
    }
}
```

**Key points:**
- Each `t.Run` subtest gets its own `TestDB` call for isolation
- Use exported constants (`repo.SSOProviderGoogle`) instead of constructors in tests
- Validate error messages contain expected constraint names or error types
- Test fixtures (e.g., `testutil.TestUserAndrew`) are seeded once and available in all tests

## Git Commit Best Practices

Each PR will be a single commit, so commits should be small (most of the time). Write descriptive commit messages following the format below.

The commit message should make it clear what the intent of this change is and the impact of the change to the user. These messages will make it to release notes that other engineers will read when doing deploys.


### Commit Message Format

Title is max length 50 chars, the body max line length is 70 chars. This ensures good rendering in git and Github.

#### Changes to Existing Functionality

```
<package-name>: short high level description

<first stanza explains how the current solution worked and why the change was required>

<second stanza explains the new change and why certain decisions were made to implement it that way>
```

**Example:**

```
domains/users: add support for multi-org

Previously, a user could only belong to a single organization. This constraint was enforced by db constraints. This constraint proved to be too limiting as certain users can belong to more than one organization.

This commit adds support for multi-org membership by updating the db constraint and creating a new table for db org membership.
```

#### Net New Features

```
<package-name>: short high level description

<first stanza describes the change, design decisions that went into the change and why it was needed>
```

**Example:**

```
domains/conversations: add conversation message storage

This commit adds support for storing conversation messages. Messages are stored in a separate table with a foreign key to conversations, allowing for efficient querying and pagination. The design uses a simple text field for content and a boolean flag to distinguish between user and AI messages, keeping the schema flexible for future enhancements.
```
