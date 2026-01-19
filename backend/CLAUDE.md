# Claude Instructions for Compliance Backend

## Database

### Creating Migrations

```bash
make migration name=<migration_name>
```

Creates timestamped files: `db/migrations/YYYYMMDD_HHMMSS_<name>.up.sql` and `.down.sql`

Write SQL in the `.up.sql` file, write the reverse in `.down.sql`. Migrations run automatically on server startup via `database.Migrate()`.

**Migrations must be idempotent.** Use `IF NOT EXISTS` / `IF EXISTS` where possible:
```sql
-- up.sql
CREATE TABLE IF NOT EXISTS conversations (...);
CREATE INDEX IF NOT EXISTS idx_conversations_user_id ON conversations(user_id);

-- down.sql
DROP TABLE IF EXISTS conversations;
```

### Adding Queries (sqlc)

1. Add SQL queries to `db/queries/<table>.sql`
2. Run `make generate`
3. Generated Go code appears in `internal/database/sqlc/`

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

sqlc config is in `sqlc.yaml`. UUIDs are configured to use `github.com/google/uuid.UUID`.

### Repo Pattern (internal/database/repo/)

The repo layer sits above sqlc and provides:
- Validated types for closed enums (unexported type + constructor)
- Business logic that spans multiple queries
- Transaction handling

**Pattern for closed enums:**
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

**Transaction handling:**
```go
func CreateUser(ctx context.Context, db *database.DB, params CreateUserParams) (sqlc.User, error) {
    var user sqlc.User
    err := db.WithTx(ctx, func(tx *database.DB) error {
        // use tx, not db, inside this function
        user, err = tx.CreateUser(ctx, ...)
        return err
    })
    return user, err
}
```

`WithTx` is idempotent - if already in a transaction, it's a no-op.

### Code Generation

```bash
make generate  # runs ogen (OpenAPI) and sqlc
```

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
