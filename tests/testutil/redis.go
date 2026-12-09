package testutil

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
	rediscontainer "github.com/testcontainers/testcontainers-go/modules/redis"
)

const testRedisImage = "redis:7-alpine"

type RedisTestInstance struct {
	Container *rediscontainer.RedisContainer
	Client    *sharedredis.Redis
	Config    config.RedisConfig
}

func SetupRedis(ctx context.Context) (*RedisTestInstance, error) {
	container, err := rediscontainer.Run(ctx, testRedisImage)
	if err != nil {
		return nil, fmt.Errorf("start Redis container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		_ = terminateRedisContainer(container)
		return nil, fmt.Errorf("get Redis container host: %w", err)
	}
	port, err := container.MappedPort(ctx, "6379/tcp")
	if err != nil {
		_ = terminateRedisContainer(container)
		return nil, fmt.Errorf("get Redis container port: %w", err)
	}

	cfg := config.RedisConfig{
		Host: host,
		Port: port.Port(),
		DB:   0,
	}
	client, err := sharedredis.Connect(cfg)
	if err != nil {
		_ = terminateRedisContainer(container)
		return nil, fmt.Errorf("connect to Redis container: %w", err)
	}

	return &RedisTestInstance{Container: container, Client: client, Config: cfg}, nil
}

func (instance *RedisTestInstance) Close() error {
	if instance == nil {
		return nil
	}
	var joined error
	if instance.Client != nil {
		joined = errors.Join(joined, instance.Client.Close())
	}
	joined = errors.Join(joined, terminateRedisContainer(instance.Container))
	return joined
}

func terminateRedisContainer(container *rediscontainer.RedisContainer) error {
	if container == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := container.Terminate(ctx); err != nil {
		return fmt.Errorf("terminate Redis container: %w", err)
	}
	return nil
}
