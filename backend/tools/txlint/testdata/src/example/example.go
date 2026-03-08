package example

import "context"

type Tx struct{}

type Queries struct{}

func (q *Queries) WithTx(tx Tx) *Queries { return q }
func (q *Queries) CreateUser(ctx context.Context, name string) error {
	return nil
}

type Pool struct{}

func WithTx(ctx context.Context, pool Pool, fn func(tx Tx) error) error {
	return fn(Tx{})
}

type Database struct{}

func (db Database) WithTx(ctx context.Context, fn func(tx Tx) error) error {
	return fn(Tx{})
}

type Domain struct {
	db      Pool
	queries *Queries
}

func good(ctx context.Context, d *Domain) {
	// Correct: uses queriesTx inside the callback
	WithTx(ctx, d.db, func(tx Tx) error {
		queriesTx := d.queries.WithTx(tx)
		return queriesTx.CreateUser(ctx, "alice")
	})
}

func bad(ctx context.Context, d *Domain) {
	// Wrong: uses d.queries inside the callback
	WithTx(ctx, d.db, func(tx Tx) error {
		return d.queries.CreateUser(ctx, "alice") // want `use of .queries inside WithTx callback; use queriesTx instead`
	})
}

func badMethodStyle(ctx context.Context, d *Domain, db Database) {
	// Wrong: selector-style WithTx call with d.queries in body
	db.WithTx(ctx, func(tx Tx) error {
		d.queries.CreateUser(ctx, "alice") // want `use of .queries inside WithTx callback; use queriesTx instead`
		return nil
	})
}

func goodOutsideTx(ctx context.Context, d *Domain) {
	// Fine: d.queries outside of WithTx
	d.queries.CreateUser(ctx, "alice")
}
