//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
	"github.com/google/uuid"
)

// newTestRedis connects to the TEST_REDIS_* server. DB 1 is reserved for
// tests and is flushed before each test, so nothing touches production data.
func newTestRedis(t *testing.T) (*redis.Redis, config.RedisConfig) {
	t.Helper()

	cfg, err := config.LoadTestRedisConfig()
	if err != nil {
		t.Fatalf("load TEST_REDIS_* config: %v", err)
	}
	if cfg.DB != 1 {
		t.Fatalf("integration tests require TEST_REDIS_DB=1, got %d", cfg.DB)
	}

	client, err := redis.Connect(*cfg)
	if err != nil {
		t.Fatalf("connect to test Redis: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close test Redis: %v", err)
		}
	})
	if err := client.Client().FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("flush test Redis DB 1: %v", err)
	}
	return client, *cfg
}

func TestIntegration_TenantCacheIsolatesTenants(t *testing.T) {
	client, cfg := newTestRedis(t)
	cache, err := redis.NewTenantCache(client.Infra(), cfg.KeyPrefix)
	if err != nil {
		t.Fatal(err)
	}

	tenantA := tenantctx.WithTenant(context.Background(), uuid.New())
	tenantB := tenantctx.WithTenant(context.Background(), uuid.New())
	if err := cache.Set(tenantA, "profile", "a-value", time.Minute); err != nil {
		t.Fatal(err)
	}

	var value string
	found, err := cache.Get(tenantB, "profile", &value)
	if err != nil {
		t.Fatalf("tenant B read: %v", err)
	}
	if found {
		t.Fatalf("tenant B read tenant A's value: %q", value)
	}

	found, err = cache.Get(tenantA, "profile", &value)
	if err != nil || !found || value != "a-value" {
		t.Fatalf("tenant A read = (%q, %v, %v)", value, found, err)
	}
}

func TestIntegration_InvalidateTenantOnlyAffectsOneTenant(t *testing.T) {
	client, cfg := newTestRedis(t)
	cache, err := redis.NewTenantCache(client.Infra(), cfg.KeyPrefix)
	if err != nil {
		t.Fatal(err)
	}

	tenantA := tenantctx.WithTenant(context.Background(), uuid.New())
	tenantB := tenantctx.WithTenant(context.Background(), uuid.New())
	if err := cache.Set(tenantA, "profile", "a1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := cache.Set(tenantB, "profile", "b1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := cache.InvalidateTenant(tenantA); err != nil {
		t.Fatal(err)
	}
	if err := cache.Set(tenantA, "profile", "a2", time.Minute); err != nil {
		t.Fatal(err)
	}

	var value string
	found, err := cache.Get(tenantA, "profile", &value)
	if err != nil || !found || value != "a2" {
		t.Fatalf("tenant A after invalidation = (%q, %v, %v)", value, found, err)
	}
	found, err = cache.Get(tenantB, "profile", &value)
	if err != nil || !found || value != "b1" {
		t.Fatalf("tenant B after tenant A invalidation = (%q, %v, %v)", value, found, err)
	}

	// The old entry still exists under version 0; it is unreachable and will
	// be removed by its TTL rather than by a cross-tenant scan.
	id, _ := tenantctx.FromContext(tenantA)
	oldKey := cfg.KeyPrefix + "t:" + id.String() + ":v0:profile"
	if err := client.Client().Get(context.Background(), oldKey).Err(); err != nil {
		t.Fatalf("old versioned key should still exist: %v", err)
	}
}

func TestIntegration_GlobalCacheDeleteByPrefixEscapesGlob(t *testing.T) {
	client, cfg := newTestRedis(t)
	cache, err := redis.NewGlobalCache(client.Infra(), cfg.KeyPrefix)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if err := cache.Set(ctx, "reports*special", "one", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := cache.Set(ctx, "reportsABCother", "two", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := cache.DeleteByPrefix(ctx, "reports*"); err != nil {
		t.Fatal(err)
	}

	var value string
	found, err := cache.Get(ctx, "reports*special", &value)
	if err != nil || found {
		t.Fatalf("key with literal glob prefix still present: found=%v err=%v", found, err)
	}
	found, err = cache.Get(ctx, "reportsABCother", &value)
	if err != nil || !found {
		t.Fatalf("escaped prefix deleted the wrong key: found=%v err=%v", found, err)
	}
}
