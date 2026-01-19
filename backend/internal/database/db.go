package database

import (
	"context"

	"github.com/carloruiz/compliance/internal/database/sqlc"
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
		return err
	}
	defer tx.Rollback(ctx)

	txDB := &DB{
		pool:    d.pool,
		Queries: sqlc.New(tx),
		inTx:    true,
	}
	if err := fn(txDB); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
