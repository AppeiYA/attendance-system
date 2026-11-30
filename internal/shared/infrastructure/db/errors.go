package db

import (
	"errors"

	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
)

var (
	// ErrNoTenantContext is returned when tenant-scoped work is attempted
	// without a tenant in the context. No transaction is opened in that case.
	// It is the shared tenant error, kept here so existing callers and
	// errors.Is checks keep working.
	ErrNoTenantContext = tenantctx.ErrNoTenantContext

	// ErrNoTransaction is returned when a tenant repository is used outside a
	// transaction. Tenant repositories never receive the connection pool.
	ErrNoTransaction = errors.New("db: no transaction in context")
)
