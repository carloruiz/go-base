package database

import (
	"context"

	"github.com/carloruiz/compliance/internal/database/sqlc"
	"github.com/cockroachdb/errors"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	pool *pgxpool.Pool
	*sqlc.Queries
	inTx bool
}

func NewDB(pool *pgxpool.Pool) *DB {
	return &DB{
		pool:    pool,
		Queries: sqlc.New(pool),
	}
}

func (d *DB) WithTx(ctx context.Context, fn func(tx *DB) error) error {
	if d.inTx {
		return fn(d)
	}

	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer tx.Rollback(ctx)

	txDB := &DB{
		pool:    d.pool,
		Queries: sqlc.New(tx),
		inTx:    true,
	}
	if err := fn(txDB); err != nil {
		return errors.WithStack(err)
	}
	return errors.Wrap(tx.Commit(ctx), "failed to commit transaction")
}

// TxDB represents a database transaction that can be rolled back.
type TxDB struct {
	*DB
	rollback func(ctx context.Context) error
}

// Rollback aborts the transaction, undoing all changes.
func (t *TxDB) Rollback(ctx context.Context) error {
	return t.rollback(ctx)
}

// BeginTx starts a new transaction and returns a TxDB.
// Use TxDB.Rollback() to abort the transaction.
// This is primarily useful for testing where you want to rollback after each test.
func (d *DB) BeginTx(ctx context.Context) (*TxDB, error) {
	if d.inTx {
		return &TxDB{DB: d, rollback: func(ctx context.Context) error { return nil }}, nil
	}

	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin transaction")
	}

	txDB := &DB{
		pool:    d.pool,
		Queries: sqlc.New(tx),
		inTx:    true,
	}
	return &TxDB{DB: txDB, rollback: tx.Rollback}, nil
}
