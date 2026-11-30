package db

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
)

// setTenantSQL writes the tenant into PostgreSQL's transaction-local GUC.
// The third argument (true) makes the setting local to the transaction, never
// to the pooled session. The tenant is a bound parameter, so neither the SQL
// text nor the OpenTelemetry span carries the value: otelsql records only the
// statement with placeholders and never the arguments.
const setTenantSQL = "SELECT set_config('app.current_tenant', $1, true)"

type TransactionManager struct {
	db *DB
}

func NewTransactionManager(database *DB) *TransactionManager {
	return &TransactionManager{
		db: database,
	}
}

func (m *TransactionManager) WithinTransaction(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	// A nested call must join the outer transaction instead of starting a
	// second one; the RLS setting is already in effect there.
	if _, ok := executorFrom(ctx); ok {
		return fn(ctx)
	}

	tenantID, ok := tenantFrom(ctx)
	if !ok {
		return ErrNoTenantContext
	}

	tx, err := m.db.pool().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	// Runs on normal returns and on panics. On panic the deferred rollback
	// completes before the panic continues up the stack.
	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			slog.ErrorContext(ctx, "failed to roll back transaction", slog.String("error.message", err.Error()))
		}
	}()

	if _, err := tx.ExecContext(ctx, setTenantSQL, tenantID.String()); err != nil {
		return err
	}

	ctx = WithExecutor(ctx, tx)

	if err := fn(ctx); err != nil {
		return err
	}

	return tx.Commit()
}
