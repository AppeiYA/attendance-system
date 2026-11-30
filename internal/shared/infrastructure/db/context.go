package db

import (
	"context"

	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type executorKey struct{}

// WithTenant attaches the tenant that the current request is operating on.
// WithinTransaction requires it; without it no tenant-scoped work can start.
//
// The implementation moved to the shared tenant package so Redis
// infrastructure can use the same context key without importing db. This
// wrapper keeps all existing call sites unchanged.
func WithTenant(ctx context.Context, tenantID uuid.UUID) context.Context {
	return tenantctx.WithTenant(ctx, tenantID)
}

// tenantFrom reports the tenant attached to ctx. uuid.Nil is treated as no
// tenant so a zero value can never silently be written to RLS settings.
func tenantFrom(ctx context.Context) (uuid.UUID, bool) {
	return tenantctx.FromContext(ctx)
}

// WithExecutor attaches a transaction to ctx, making it the executor used by
// tenant repositories. Passing anything other than *sqlx.Tx is ignored by
// Executor, so the pool cannot be smuggled in through the context.
func WithExecutor(ctx context.Context, exec Executor) context.Context {
	return context.WithValue(ctx, executorKey{}, exec)
}

// executorFrom only accepts *sqlx.Tx: tenant queries must never fall back to
// the pool.
func executorFrom(ctx context.Context) (*sqlx.Tx, bool) {
	exec, ok := ctx.Value(executorKey{}).(*sqlx.Tx)
	if !ok || exec == nil {
		return nil, false
	}
	return exec, true
}
