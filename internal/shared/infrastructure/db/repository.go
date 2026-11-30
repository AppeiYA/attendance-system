package db

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// Repository is the base for tenant-scoped repositories. Its executor always
// comes from a transaction in the context, so a query cannot silently run
// with the RLS setting unset.
type Repository struct {
	db *DB
}

func NewRepository(database *DB) Repository {
	return Repository{
		db: database,
	}
}

func (r Repository) Executor(ctx context.Context) (Executor, error) {
	return r.db.Executor(ctx)
}

// GlobalRepository is the explicit base for tables without a tenant column
// (users, membership lookups at login, tenant lookups). It holds the pool
// directly and is a different type with a different constructor, so a tenant
// repository cannot acquire it by accident.
type GlobalRepository struct {
	pool *sqlx.DB
}

func NewGlobalRepository(database *DB) GlobalRepository {
	return GlobalRepository{
		pool: database.pool(),
	}
}

// Executor returns the pool for non-tenant queries. It never consults the
// context: there is no tenant RLS setting to inherit.
func (r GlobalRepository) Executor() Executor {
	return r.pool
}

// Pool exposes the underlying handle for infrastructure that genuinely needs
// it (for example health checks or migration tooling in tests).
func (r GlobalRepository) Pool() *sqlx.DB {
	return r.pool
}
