// Command migrate-test runs database migrations for the test database.
// This is meant to be run once before parallel tests start.
package main

import (
	"context"
	"log"

	"github.com/carloruiz/compliance/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testDSN = "postgres://test_webserver@localhost:26258/test_compliance_db?sslmode=disable"

func main() {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, testDSN)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	log.Println("migrations completed successfully")
}
