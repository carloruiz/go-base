package example

import "context"

type Queries struct{}

func (q *Queries) CreateUser(ctx context.Context, name string) error {
	return nil
}

type DB struct {
	*Queries
}

func (d *DB) WithTx(ctx context.Context, fn func(tx *DB) error) error {
	return fn(d)
}

func good(ctx context.Context, db *DB) {
	// This is correct - using tx inside the callback
	db.WithTx(ctx, func(tx *DB) error {
		return tx.CreateUser(ctx, "alice")
	})
}

func bad(ctx context.Context, db *DB) {
	// This is wrong - using db instead of tx
	db.WithTx(ctx, func(tx *DB) error {
		return db.CreateUser(ctx, "alice") // want `use of outer "db" inside WithTx callback; use the tx parameter instead`
	})
}

func badMultiple(ctx context.Context, db *DB) {
	db.WithTx(ctx, func(tx *DB) error {
		db.CreateUser(ctx, "alice") // want `use of outer "db" inside WithTx callback; use the tx parameter instead`
		db.CreateUser(ctx, "bob")   // want `use of outer "db" inside WithTx callback; use the tx parameter instead`
		return nil
	})
}
