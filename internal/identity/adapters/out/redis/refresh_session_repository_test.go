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
	getFn  func(ctx context.Context, key string) ([]byte, error)
	evalFn func(ctx context.Context, script string, keys []string, args ...any) (any, error)
}

var _ sharedredis.Client = (*stubRedisClient)(nil)

func (s *stubRedisClient) Get(ctx context.Context, key string) ([]byte, error) {
	return s.getFn(ctx, key)
}
func (s *stubRedisClient) Set(context.Context, string, []byte, time.Duration) error { return nil }
func (s *stubRedisClient) Delete(context.Context, string) error                     { return nil }
func (s *stubRedisClient) Incr(context.Context, string) (int64, error)              { return 0, nil }
func (s *stubRedisClient) Eval(
	ctx context.Context,
	script string,
	keys []string,
	args ...any,
) (any, error) {
	if s.evalFn != nil {
		return s.evalFn(ctx, script, keys, args...)
	}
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
		}, "dev:", time.Hour, 0)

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
		}, "dev:", time.Hour, 0)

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
		}, "dev:", time.Hour, 0)

		active, err := repo.IsSessionActive(context.Background(), "ses-123")
		if !errors.Is(err, identityout.ErrRefreshSessionStore) {
			t.Fatalf("expected ErrRefreshSessionStore, got %v", err)
		}
		if active {
			t.Fatal("expected active to be false on error")
		}
	})
}

func createSessionFixture() identityout.CreateRefreshSession {
	return identityout.CreateRefreshSession{
		SessionID: "ses-new",
		UserID:    "user-1",
		TokenHash: "hash-new",
		UserAgent: "test-agent",
		IP:        "203.0.113.10",
	}
}

func TestRefreshSessionRepository_CreateParsesEviction(t *testing.T) {
	var gotMax any
	repo := NewRefreshSessionRepository(&stubRedisClient{
		evalFn: func(
			_ context.Context,
			_ string,
			_ []string,
			args ...any,
		) (any, error) {
			gotMax = args[10]
			return []any{
				"ok", "1",
				"ses-old", "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b",
				"2026-01-01T10:00:00Z", "2026-01-01T11:00:00Z",
				"old-agent", "198.51.100.7",
			}, nil
		},
	}, "dev:", time.Hour, 5)

	result, err := repo.Create(context.Background(), createSessionFixture())
	if err != nil {
		t.Fatalf("Create() unexpected error = %v", err)
	}
	if gotMax != 5 {
		t.Fatalf("max sessions ARGV = %v, want 5", gotMax)
	}
	if result.EvictedCount != 1 {
		t.Fatalf("evicted count = %d, want 1", result.EvictedCount)
	}
	if result.Evicted == nil {
		t.Fatal("evicted session details = nil")
	}
	if result.Evicted.SessionID != "ses-old" ||
		result.Evicted.UserAgent != "old-agent" ||
		result.Evicted.IP != "198.51.100.7" {
		t.Fatalf("evicted session = %+v", result.Evicted)
	}
	if result.Evicted.TenantID.String() != "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b" {
		t.Fatalf("evicted tenant = %s", result.Evicted.TenantID)
	}
	if result.Evicted.LastUsedAt.IsZero() {
		t.Fatal("evicted last used time was not parsed")
	}
}

func TestRefreshSessionRepository_CreateWithoutEviction(t *testing.T) {
	repo := NewRefreshSessionRepository(&stubRedisClient{
		evalFn: func(context.Context, string, []string, ...any) (any, error) {
			return []any{"ok", "0"}, nil
		},
	}, "dev:", time.Hour, 5)

	result, err := repo.Create(context.Background(), createSessionFixture())
	if err != nil {
		t.Fatalf("Create() unexpected error = %v", err)
	}
	if result.EvictedCount != 0 || result.Evicted != nil {
		t.Fatalf("result = %+v, want no eviction", result)
	}
}

func TestRefreshSessionRepository_PlatformCreateIsUncapped(t *testing.T) {
	var gotMax any
	repo := NewPlatformRefreshSessionRepository(&stubRedisClient{
		evalFn: func(
			_ context.Context,
			_ string,
			_ []string,
			args ...any,
		) (any, error) {
			gotMax = args[10]
			return []any{"ok", "0"}, nil
		},
	}, "dev:", time.Hour)

	if _, err := repo.Create(context.Background(), createSessionFixture()); err != nil {
		t.Fatalf("Create() unexpected error = %v", err)
	}
	if gotMax != 0 {
		t.Fatalf("platform max sessions ARGV = %v, want 0", gotMax)
	}
}

func TestRefreshSessionRepository_CreateRejectsUnexpectedReply(t *testing.T) {
	repo := NewRefreshSessionRepository(&stubRedisClient{
		evalFn: func(context.Context, string, []string, ...any) (any, error) {
			return []any{"unexpected"}, nil
		},
	}, "dev:", time.Hour, 5)

	if _, err := repo.Create(context.Background(), createSessionFixture()); !errors.Is(err, identityout.ErrRefreshSessionStore) {
		t.Fatalf("error = %v, want ErrRefreshSessionStore", err)
	}
}
