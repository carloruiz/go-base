package database

import (
	"context"

	"github.com/cockroachdb/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Pool is the interface for database operations. Both *pgxpool.Pool and pgx.Tx
// implement this interface, allowing domains to work with either a connection
// pool (production) or a transaction (testing with auto-rollback).
type Pool interface {
	Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	Query(context.Context, string, ...interface{}) (pgx.Rows, error)
	QueryRow(context.Context, string, ...interface{}) pgx.Row
	Begin(context.Context) (pgx.Tx, error)
}

// WithTxer is implemented by sqlc-generated Queries types.
type WithTxer[T any] interface {
	WithTx(tx pgx.Tx) T
}

// WithTx executes fn within a database transaction.
// The sqlc-generated Queries type is passed to fn with the transaction bound.
func WithTx[Q WithTxer[Q]](ctx context.Context, pool Pool, q Q, fn func(q Q) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "begin transaction")
	}
	defer tx.Rollback(ctx)

	if err := fn(q.WithTx(tx)); err != nil {
		return errors.WithStack(err)
	}
	return errors.Wrap(tx.Commit(ctx), "commit transaction")
}
