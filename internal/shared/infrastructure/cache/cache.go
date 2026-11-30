// Package cache defines the cache ports used by repositories.
//
// Tenant-owned data and global identity data use different ports. A tenant
// repository that asks for Cache cannot be handed a GlobalCache, because the
// two interfaces are structurally different.
package cache

import (
	"context"
	"time"
)

// Store is the shared read/write/delete surface. It deliberately does not
// include any prefix-deletion operation: deleting by prefix is only safe on
// the global cache, where an escaped prefix cannot cross a tenant boundary.
type Store interface {
	Get(ctx context.Context, key string, dest any) (bool, error)
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// Cache is the tenant-facing port. Invalidation needs a tenant context; the
// tenant prefix itself is never passed in by callers.
type Cache interface {
	Store

	InvalidateTenant(ctx context.Context) error
}

// GlobalCache is the port for data that is not owned by a tenant (identity
// lookups, for example). It has no tenant prefix and no version counter.
type GlobalCache interface {
	Store

	DeleteByPrefix(ctx context.Context, prefix string) error
}
