package redis

import goredis "github.com/redis/go-redis/v9"

type Redis struct {
	client    *goredis.Client
	adapter   Client
	keyPrefix string
}

// New wraps a Redis client. keyPrefix is prepended to every key written by
// the cache and limiter infrastructure (it comes from REDIS_KEY_PREFIX).
func New(client *goredis.Client, keyPrefix string) *Redis {
	return &Redis{
		client:    client,
		adapter:   &redisClient{client: client},
		keyPrefix: keyPrefix,
	}
}

// Client exposes the raw client for health checks and connection management.
func (r *Redis) Client() *goredis.Client {
	return r.client
}

// Infra returns the narrow client used by caches and rate limiters.
func (r *Redis) Infra() Client {
	return r.adapter
}

// KeyPrefix is the configured REDIS_KEY_PREFIX.
func (r *Redis) KeyPrefix() string {
	return r.keyPrefix
}
