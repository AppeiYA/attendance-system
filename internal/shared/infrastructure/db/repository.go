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

// Executor returns the transaction attached to ctx when one is present, and
// the pool otherwise. Global tables have no RLS setting to inherit, so unlike
// the tenant Repository a pool fallback is always correct; joining the ambient
// transaction is what makes multi-table global writes atomic.
//
// The context is variadic only so callers that intentionally run a global
// query outside a request (health checks, test fixtures) can say so by passing
// nothing. Normal application code must pass its context so it joins the
// ambient transaction.
func (r GlobalRepository) Executor(ctx ...context.Context) Executor {
	if len(ctx) > 0 && ctx[0] != nil {
		if tx, ok := executorFrom(ctx[0]); ok {
			return tx
		}
	}
	return r.pool
}

// Pool exposes the underlying handle for infrastructure that genuinely needs
// it (for example health checks or migration tooling in tests).
func (r GlobalRepository) Pool() *sqlx.DB {
	return r.pool
}
