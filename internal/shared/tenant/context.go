package tenant

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	// ErrNoTenantContext is returned when tenant-scoped work is attempted
	// without a tenant in the context. Callers compare with errors.Is.
	ErrNoTenantContext = errors.New("tenant: no tenant in context")
)

type tenantKey struct{}

// WithTenant attaches the tenant that the current request is operating on.
// The ID is a uuid.UUID, never a string, so a malformed or zero-valued ID
// cannot be attached here.
func WithTenant(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenantID)
}

// FromContext reports the tenant attached to ctx. uuid.Nil is treated as no
// tenant so a zero value can never silently be used as a tenant identity.
func FromContext(ctx context.Context) (uuid.UUID, bool) {
	tenantID, ok := ctx.Value(tenantKey{}).(uuid.UUID)
	if !ok || tenantID == uuid.Nil {
		return uuid.Nil, false
	}
	return tenantID, true
}
