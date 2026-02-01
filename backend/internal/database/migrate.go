package database

import (
	"context"

	"github.com/carloruiz/compliance/db"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/cockroachdb/errors"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/cockroachdb"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// Migrate runs all pending database migrations.
// Uses the cockroachdb driver which is compatible with CockroachDB
// (pgx driver uses pg_advisory_lock which CockroachDB doesn't support).
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	source, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return errors.Wrap(err, "failed to create migration source")
	}

	sqlDB := stdlib.OpenDBFromPool(pool)

	driver, err := cockroachdb.WithInstance(sqlDB, &cockroachdb.Config{})
	if err != nil {
		return errors.Wrap(err, "failed to create migration driver")
	}

	m, err := migrate.NewWithInstance("iofs", source, "cockroachdb", driver)
	if err != nil {
		return errors.Wrap(err, "failed to create migrator")
	}
	defer m.Close()

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			logging.Infof(ctx, "database migrations up to date")
			return nil
		}
		return errors.Wrap(err, "failed to run migrations")
	}

	logging.Infof(ctx, "database migrations completed successfully")
	return nil
}
