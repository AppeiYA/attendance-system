package schedulesout

import "context"

// TransactionManager runs a callback inside a tenant-scoped database
// transaction. All repository calls made with the context passed to fn share
// the same transaction; the transaction is committed when fn returns nil and
// rolled back otherwise.
type TransactionManager interface {
	WithinTransaction(ctx context.Context, fn func(context.Context) error) error
}
