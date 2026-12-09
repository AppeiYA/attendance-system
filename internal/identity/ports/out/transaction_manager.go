package identityout

import "context"

// TransactionManager runs a callback in a transaction that is not tenant
// scoped. Identity tables are global: they have no tenant column and no RLS.
type TransactionManager interface {
	WithinGlobalTransaction(ctx context.Context, fn func(context.Context) error) error
}