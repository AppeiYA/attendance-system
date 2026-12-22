package organizationout

import "context"

// TransactionManager runs a callback in a tenant-scoped transaction. The
// tenant must already be attached to ctx; implementations reject a missing
// tenant rather than falling back to the connection pool.
type TransactionManager interface {
	WithinTransaction(ctx context.Context, fn func(context.Context) error) error
}
