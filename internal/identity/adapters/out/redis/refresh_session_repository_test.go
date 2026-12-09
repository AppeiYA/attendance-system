package identityredis

import (
	"context"
	"errors"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
)

type stubRedisClient struct {
	getFn func(ctx context.Context, key string) ([]byte, error)
}

var _ sharedredis.Client = (*stubRedisClient)(nil)

func (s *stubRedisClient) Get(ctx context.Context, key string) ([]byte, error) {
	return s.getFn(ctx, key)
}
func (s *stubRedisClient) Set(context.Context, string, []byte, time.Duration) error { return nil }
func (s *stubRedisClient) Delete(context.Context, string) error                     { return nil }
func (s *stubRedisClient) Incr(context.Context, string) (int64, error)              { return 0, nil }
func (s *stubRedisClient) Eval(context.Context, string, []string, ...any) (any, error) {
	return nil, nil
}
func (s *stubRedisClient) Scan(context.Context, string, int64) ([]string, error) { return nil, nil }

func TestRefreshSessionRepository_IsSessionActive(t *testing.T) {
	t.Run("empty session ID returns false without querying redis", func(t *testing.T) {
		called := false
		repo := NewRefreshSessionRepository(&stubRedisClient{
			getFn: func(context.Context, string) ([]byte, error) {
				called = true
				return nil, nil
			},
		}, "dev:", time.Hour)

		active, err := repo.IsSessionActive(context.Background(), "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if active {
			t.Fatal("expected inactive for empty session ID")
		}
		if called {
			t.Fatal("expected redis Get not to be called for empty session ID")
		}
	})

	t.Run("existing session key returns true", func(t *testing.T) {
		var gotKey string
		repo := NewRefreshSessionRepository(&stubRedisClient{
			getFn: func(_ context.Context, key string) ([]byte, error) {
				gotKey = key
				return []byte("token-hash"), nil
			},
		}, "dev:", time.Hour)

		active, err := repo.IsSessionActive(context.Background(), "ses-123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !active {
			t.Fatal("expected session to be active")
		}
		if gotKey != "dev:identity:refresh:session:ses-123" {
			t.Fatalf("key = %q, want %q", gotKey, "dev:identity:refresh:session:ses-123")
		}
	})

	t.Run("missing session key returns false without error", func(t *testing.T) {
		repo := NewPlatformRefreshSessionRepository(&stubRedisClient{
			getFn: func(context.Context, string) ([]byte, error) {
				return nil, goredis.Nil
			},
		}, "dev:", time.Hour)

		active, err := repo.IsSessionActive(context.Background(), "ses-revoked")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if active {
			t.Fatal("expected revoked/missing session to be inactive")
		}
	})

	t.Run("redis failure returns ErrRefreshSessionStore", func(t *testing.T) {
		repo := NewRefreshSessionRepository(&stubRedisClient{
			getFn: func(context.Context, string) ([]byte, error) {
				return nil, errors.New("connection refused")
			},
		}, "dev:", time.Hour)

		active, err := repo.IsSessionActive(context.Background(), "ses-123")
		if !errors.Is(err, identityout.ErrRefreshSessionStore) {
			t.Fatalf("expected ErrRefreshSessionStore, got %v", err)
		}
		if active {
			t.Fatal("expected active to be false on error")
		}
	})
}
