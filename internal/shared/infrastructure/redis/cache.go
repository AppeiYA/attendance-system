package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	cacheport "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/cache"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// These scripts read the tenant's current version and use it in the same
// round trip as the data operation. A concurrent InvalidateTenant therefore
// cannot make a write land in a version that is no longer current.
const (
	versionedGetScript = `
local version = redis.call("GET", KEYS[1]) or "0"
return redis.call("GET", ARGV[1] .. version .. ":" .. ARGV[2])
`

	versionedSetScript = `
local version = redis.call("GET", KEYS[1]) or "0"
redis.call("SET", ARGV[1] .. version .. ":" .. ARGV[2], ARGV[3], "PX", ARGV[4])
return 1
`

	versionedDeleteScript = `
local version = redis.call("GET", KEYS[1]) or "0"
return redis.call("DEL", ARGV[1] .. version .. ":" .. ARGV[2])
`
)

// ErrNoTenantContext is returned when tenant-scoped cache work is attempted
// without a tenant in the context. It is the shared tenant error, so callers
// can compare with errors.Is against db.ErrNoTenantContext as well.
var ErrNoTenantContext = tenantctx.ErrNoTenantContext

// TenantCache is the tenant-facing cache. Every logical key is expanded to
// <prefix>t:<tenant-id>:v<version>:<key>, where the tenant ID comes from the
// context and the version comes from a per-tenant counter. Callers never pass
// a prefix; they cannot address another tenant's keys.
type TenantCache struct {
	client    Client
	keyPrefix string
}

func NewTenantCache(client Client, keyPrefix string) (*TenantCache, error) {
	if err := validatePrefix(keyPrefix); err != nil {
		return nil, err
	}
	return &TenantCache{client: client, keyPrefix: keyPrefix}, nil
}

// versionKey is the counter key, e.g. "t:<uuid>:v". The uuid.UUID type keeps
// tenant IDs from ever being represented as arbitrary strings here.
func (c *TenantCache) versionKey(tenantID uuid.UUID) string {
	return c.keyPrefix + "t:" + tenantID.String() + ":v"
}

// keyBase is the part of a data key before the version number.
func (c *TenantCache) keyBase(tenantID uuid.UUID) string {
	return c.versionKey(tenantID)
}

func (c *TenantCache) Get(
	ctx context.Context,
	key string,
	dest any,
) (bool, error) {
	tenantID, ok := tenantctx.FromContext(ctx)
	if !ok {
		return false, ErrNoTenantContext
	}
	if err := validateKey(key); err != nil {
		return false, err
	}

	data, err := c.client.Eval(
		ctx,
		versionedGetScript,
		[]string{c.versionKey(tenantID)},
		c.keyBase(tenantID), key,
	)
	if errors.Is(err, goredis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	raw, ok := data.(string)
	if !ok {
		return false, fmt.Errorf("redis: unexpected versioned get reply %T", data)
	}
	if err := json.Unmarshal([]byte(raw), dest); err != nil {
		return false, err
	}
	return true, nil
}

func (c *TenantCache) Set(
	ctx context.Context,
	key string,
	value any,
	ttl time.Duration,
) error {
	tenantID, ok := tenantctx.FromContext(ctx)
	if !ok {
		return ErrNoTenantContext
	}
	if err := validateKey(key); err != nil {
		return err
	}
	millis, err := ttlMillis(ttl)
	if err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	_, err = c.client.Eval(
		ctx,
		versionedSetScript,
		[]string{c.versionKey(tenantID)},
		c.keyBase(tenantID), key, data, strconv.FormatInt(millis, 10),
	)
	return err
}

func (c *TenantCache) Delete(ctx context.Context, key string) error {
	tenantID, ok := tenantctx.FromContext(ctx)
	if !ok {
		return ErrNoTenantContext
	}
	if err := validateKey(key); err != nil {
		return err
	}

	_, err := c.client.Eval(
		ctx,
		versionedDeleteScript,
		[]string{c.versionKey(tenantID)},
		c.keyBase(tenantID), key,
	)
	return err
}

// InvalidateTenant bumps the tenant's version atomically. Every subsequent
// read or write uses the new version; entries written under the old version
// are left to expire by their TTL.
func (c *TenantCache) InvalidateTenant(ctx context.Context) error {
	tenantID, ok := tenantctx.FromContext(ctx)
	if !ok {
		return ErrNoTenantContext
	}
	_, err := c.client.Incr(ctx, c.versionKey(tenantID))
	return err
}

func ttlMillis(ttl time.Duration) (int64, error) {
	if ttl <= 0 {
		return 0, fmt.Errorf("%w: TTL must be positive", ErrInvalidKey)
	}
	// Round sub-millisecond TTLs up so PX is never given a zero duration.
	return int64((ttl + time.Millisecond - 1) / time.Millisecond), nil
}

// GlobalCache holds identity data that is not tenant-owned. It is a different
// type with a different constructor from TenantCache, so a tenant repository
// cannot receive it by accident. Its keys have no tenant prefix or version.
type GlobalCache struct {
	client    Client
	keyPrefix string
}

func NewGlobalCache(client Client, keyPrefix string) (*GlobalCache, error) {
	if err := validatePrefix(keyPrefix); err != nil {
		return nil, err
	}
	return &GlobalCache{client: client, keyPrefix: keyPrefix}, nil
}

func (c *GlobalCache) key(key string) string {
	return c.keyPrefix + key
}

func (c *GlobalCache) Get(
	ctx context.Context,
	key string,
	dest any,
) (bool, error) {
	if err := validateKey(key); err != nil {
		return false, err
	}
	data, err := c.client.Get(ctx, c.key(key))
	if errors.Is(err, goredis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return false, err
	}
	return true, nil
}

func (c *GlobalCache) Set(
	ctx context.Context,
	key string,
	value any,
	ttl time.Duration,
) error {
	if err := validateKey(key); err != nil {
		return err
	}
	millis, err := ttlMillis(ttl)
	if err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, c.key(key), data, time.Duration(millis)*time.Millisecond)
}

func (c *GlobalCache) Delete(ctx context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	return c.client.Delete(ctx, c.key(key))
}

// DeleteByPrefix exists only on the global cache. Every glob metacharacter in
// the supplied prefix (and in REDIS_KEY_PREFIX) is escaped, so a prefix like
// "invoices:*" cannot delete "invoices:ABC:...".
func (c *GlobalCache) DeleteByPrefix(ctx context.Context, prefix string) error {
	if err := validateDeletePrefix(prefix); err != nil {
		return err
	}
	pattern := escapeGlob(c.keyPrefix+prefix) + "*"
	keys, err := c.client.Scan(ctx, pattern, 100)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if err := c.client.Delete(ctx, key); err != nil {
			return err
		}
	}
	return nil
}

var (
	_ cacheport.Cache       = (*TenantCache)(nil)
	_ cacheport.GlobalCache = (*GlobalCache)(nil)
)
