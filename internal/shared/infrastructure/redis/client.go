package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Client is the small Redis surface the infrastructure actually uses. Having
// an interface here (rather than a concrete *redis.Client in every type)
// makes the failure mode of caches and limiters testable without a server.
type Client interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Incr(ctx context.Context, key string) (int64, error)
	Eval(ctx context.Context, script string, keys []string, args ...any) (any, error)
	Scan(ctx context.Context, pattern string, count int64) ([]string, error)
}

type redisClient struct {
	client *goredis.Client
}

var _ Client = (*redisClient)(nil)

func (c *redisClient) Get(ctx context.Context, key string) ([]byte, error) {
	return c.client.Get(ctx, key).Bytes()
}

func (c *redisClient) Set(
	ctx context.Context,
	key string,
	value []byte,
	ttl time.Duration,
) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}

func (c *redisClient) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

func (c *redisClient) Incr(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, key).Result()
}

func (c *redisClient) Eval(
	ctx context.Context,
	script string,
	keys []string,
	args ...any,
) (any, error) {
	return goredis.NewScript(script).Run(ctx, c.client, keys, args...).Result()
}

func (c *redisClient) Scan(
	ctx context.Context,
	pattern string,
	count int64,
) ([]string, error) {
	iter := c.client.Scan(ctx, 0, pattern, count).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	return keys, iter.Err()
}
