package db

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
)

// GlobalTransactionManager runs work against global (non-RLS) tables in a
// transaction. It is separate from TransactionManager because it must not
// require a tenant: identity rows such as users and memberships belong to no
// single tenant, yet writing a user, a membership and a token must still be
// atomic.
type GlobalTransactionManager struct {
	db *DB
}

func NewGlobalTransactionManager(database *DB) *GlobalTransactionManager {
	return &GlobalTransactionManager{db: database}
}

// WithinGlobalTransaction joins an ambient transaction when one exists,
// otherwise it starts one on the shared pool.
func (m *GlobalTransactionManager) WithinGlobalTransaction(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	if _, ok := executorFrom(ctx); ok {
		return fn(ctx)
	}

	tx, err := m.db.pool().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			slog.ErrorContext(
				ctx,
				"failed to roll back global transaction",
				slog.String("error.message", err.Error()),
			)
		}
	}()

	ctx = WithExecutor(ctx, tx)

	if err := fn(ctx); err != nil {
		return err
	}

	return tx.Commit()
}
