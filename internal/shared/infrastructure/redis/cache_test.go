package redis

import (
	"context"
	"errors"
	"path"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// fakeClient is an in-memory Client that understands the scripts used by
// TenantCache. It lets the cache unit tests assert exact key shapes without
// needing a Redis server.
type fakeClient struct {
	mu     sync.Mutex
	values map[string][]byte
	err    error
}

func newFakeClient() *fakeClient {
	return &fakeClient{values: make(map[string][]byte)}
}

func (f *fakeClient) Get(_ context.Context, key string) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	value, ok := f.values[key]
	if !ok {
		return nil, goredis.Nil
	}
	return value, nil
}

func (f *fakeClient) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.values[key] = append([]byte(nil), value...)
	return nil
}

func (f *fakeClient) Delete(_ context.Context, key string) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.values, key)
	return nil
}

func (f *fakeClient) Incr(_ context.Context, key string) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	next := int64(1)
	if raw, ok := f.values[key]; ok {
		next, _ = strconv.ParseInt(string(raw), 10, 64)
		next++
	}
	f.values[key] = []byte(strconv.FormatInt(next, 10))
	return next, nil
}

func (f *fakeClient) Eval(
	_ context.Context,
	script string,
	keys []string,
	args ...any,
) (any, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	switch {
	case strings.Contains(script, `"GET", ARGV[1] .. version`):
		version := "0"
		if raw, ok := f.values[keys[0]]; ok {
			version = string(raw)
		}
		key := args[0].(string) + version + ":" + args[1].(string)
		value, ok := f.values[key]
		if !ok {
			return nil, goredis.Nil
		}
		return string(value), nil
	case strings.Contains(script, `"SET", ARGV[1] .. version`):
		version := "0"
		if raw, ok := f.values[keys[0]]; ok {
			version = string(raw)
		}
		key := args[0].(string) + version + ":" + args[1].(string)
		f.values[key] = append([]byte(nil), args[2].([]byte)...)
		return int64(1), nil
	case strings.Contains(script, `"DEL", ARGV[1] .. version`):
		version := "0"
		if raw, ok := f.values[keys[0]]; ok {
			version = string(raw)
		}
		key := args[0].(string) + version + ":" + args[1].(string)
		_, ok := f.values[key]
		delete(f.values, key)
		if ok {
			return int64(1), nil
		}
		return int64(0), nil
	default:
		return nil, errors.New("fakeClient: unexpected script")
	}
}

func (f *fakeClient) Scan(_ context.Context, pattern string, _ int64) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var keys []string
	for key := range f.values {
		matched, err := path.Match(pattern, key)
		if err != nil {
			return nil, err
		}
		if matched {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

func TestTenantCache_RequiresTenantContext(t *testing.T) {
	client := newFakeClient()
	cache, err := NewTenantCache(client, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := cache.Get(ctx, "profile", &struct{}{}); !errors.Is(err, ErrNoTenantContext) {
		t.Errorf("Get error = %v, want ErrNoTenantContext", err)
	}
	if err := cache.Set(ctx, "profile", "value", time.Minute); !errors.Is(err, ErrNoTenantContext) {
		t.Errorf("Set error = %v, want ErrNoTenantContext", err)
	}
	if err := cache.Delete(ctx, "profile"); !errors.Is(err, ErrNoTenantContext) {
		t.Errorf("Delete error = %v, want ErrNoTenantContext", err)
	}
	if err := cache.InvalidateTenant(ctx); !errors.Is(err, ErrNoTenantContext) {
		t.Errorf("InvalidateTenant error = %v, want ErrNoTenantContext", err)
	}
}

func TestTenantCacheAndGlobalCache_DoNotCollide(t *testing.T) {
	client := newFakeClient()
	tenantCache, err := NewTenantCache(client, "")
	if err != nil {
		t.Fatal(err)
	}
	globalCache, err := NewGlobalCache(client, "")
	if err != nil {
		t.Fatal(err)
	}

	tenantID := uuid.New()
	ctx := tenantctx.WithTenant(context.Background(), tenantID)
	if err := tenantCache.Set(ctx, "profile", "tenant-value", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := globalCache.Set(context.Background(), "profile", "global-value", time.Minute); err != nil {
		t.Fatal(err)
	}

	var tenantValue, globalValue string
	found, err := tenantCache.Get(ctx, "profile", &tenantValue)
	if err != nil || !found || tenantValue != "tenant-value" {
		t.Fatalf("tenant cache Get = (%q, %v, %v)", tenantValue, found, err)
	}
	found, err = globalCache.Get(context.Background(), "profile", &globalValue)
	if err != nil || !found || globalValue != "global-value" {
		t.Fatalf("global cache Get = (%q, %v, %v)", globalValue, found, err)
	}

	wantTenantKey := "t:" + tenantID.String() + ":v0:profile"
	if _, ok := client.values[wantTenantKey]; !ok {
		t.Errorf("missing tenant key %q; keys: %v", wantTenantKey, client.keys())
	}
	if _, ok := client.values["profile"]; !ok {
		t.Errorf("missing global key %q; keys: %v", "profile", client.keys())
	}
}

func (f *fakeClient) keys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	keys := make([]string, 0, len(f.values))
	for key := range f.values {
		keys = append(keys, key)
	}
	return keys
}

func TestTenantCache_InvalidationUsesVersionPerTenant(t *testing.T) {
	client := newFakeClient()
	cache, err := NewTenantCache(client, "dev:")
	if err != nil {
		t.Fatal(err)
	}
	tenantA := tenantctx.WithTenant(context.Background(), uuid.New())
	tenantB := tenantctx.WithTenant(context.Background(), uuid.New())

	if err := cache.Set(tenantA, "profile", "a", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := cache.Set(tenantB, "profile", "b", time.Minute); err != nil {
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
		t.Fatalf("tenant A after invalidate = (%q, %v, %v)", value, found, err)
	}
	found, err = cache.Get(tenantB, "profile", &value)
	if err != nil || !found || value != "b" {
		t.Fatalf("tenant B after tenant A invalidate = (%q, %v, %v)", value, found, err)
	}

	for _, key := range client.keys() {
		if !strings.HasPrefix(key, "dev:t:") {
			t.Errorf("key %q is missing REDIS_KEY_PREFIX", key)
		}
	}
}

func TestCacheKeys_RejectDelimiterAndControlCharacters(t *testing.T) {
	client := newFakeClient()
	tenantCache, err := NewTenantCache(client, "")
	if err != nil {
		t.Fatal(err)
	}
	globalCache, err := NewGlobalCache(client, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := tenantctx.WithTenant(context.Background(), uuid.New())

	for _, key := range []string{"", "a:b", "a\nb", "a\x00b", "a\rb"} {
		if _, err := tenantCache.Get(ctx, key, &struct{}{}); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("tenant Get(%q) error = %v, want ErrInvalidKey", key, err)
		}
		if err := globalCache.Set(context.Background(), key, "x", time.Minute); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("global Set(%q) error = %v, want ErrInvalidKey", key, err)
		}
	}
}

func TestEscapeGlob(t *testing.T) {
	if got, want := escapeGlob(`a*b?[c]\d`), `a\*b\?\[c\]\\d`; got != want {
		t.Errorf("escapeGlob = %q, want %q", got, want)
	}
}

func TestGlobalCache_DeleteByPrefix_EscapesGlob(t *testing.T) {
	client := newFakeClient()
	cache, err := NewGlobalCache(client, "dev:")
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

	if _, found := client.values["dev:reports*special"]; found {
		t.Error("key with literal glob characters in the prefix was not deleted")
	}
	if _, found := client.values["dev:reportsABCother"]; !found {
		t.Error("escaped prefix matched a key it should not match")
	}
}
