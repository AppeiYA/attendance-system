package db

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type DB struct {
	conn *sqlx.DB
}

func New(conn *sqlx.DB) *DB {
	return &DB{
		conn: conn,
	}
}

func (db *DB) Ping(ctx context.Context) error {
	return db.conn.PingContext(ctx)
}

func (db *DB) Close() error {
	return db.conn.Close()
}

// pool is intentionally unexported: application code must not be able to
// reach the raw pool and bypass tenant-scoped transactions. GlobalRepository
// is the explicit escape hatch for tables that have no tenant.
func (db *DB) pool() *sqlx.DB {
	return db.conn
}

// Executor returns the transaction attached to ctx. It deliberately has no
// pool fallback: a tenant query must run inside a tenant-scoped transaction.
func (db *DB) Executor(ctx context.Context) (Executor, error) {
	tx, ok := executorFrom(ctx)
	if !ok {
		return nil, ErrNoTransaction
	}
	return tx, nil
}
