package database

import (
	"context"

	"github.com/carloruiz/compliance/db"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/cockroachdb/errors"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// Migrate runs all pending database migrations.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	source, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return errors.Wrap(err, "failed to create migration source")
	}

	db := stdlib.OpenDBFromPool(pool)

	driver, err := pgx.WithInstance(db, &pgx.Config{})
	if err != nil {
		return errors.Wrap(err, "failed to create migration driver")
	}

	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		return errors.Wrap(err, "failed to create migrator")
	}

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
