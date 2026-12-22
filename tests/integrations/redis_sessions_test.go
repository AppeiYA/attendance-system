//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	identityredis "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/redis"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
)

func TestIntegration_RefreshSessionCapEvictsLeastRecentlyUsed(t *testing.T) {
	client, cfg := newTestRedis(t)
	ctx := context.Background()
	repo := identityredis.NewRefreshSessionRepository(
		client.Infra(), cfg.KeyPrefix, time.Hour, 3,
	)

	base := cfg.KeyPrefix + "identity:refresh:"
	userID := "user-cap"
	sessions := []struct {
		id   string
		hash string
	}{
		{"ses-1", "hash-1"},
		{"ses-2", "hash-2"},
		{"ses-3", "hash-3"},
	}
	for _, session := range sessions {
		if _, err := repo.Create(ctx, identityout.CreateRefreshSession{
			SessionID: session.id,
			UserID:    userID,
			TokenHash: session.hash,
			UserAgent: "agent-" + session.id,
			IP:        "203.0.113.1",
		}); err != nil {
			t.Fatalf("create %s: %v", session.id, err)
		}
	}

	// Make the sessions' activity order explicit. ses-1 is the oldest.
	for i, session := range sessions {
		if err := client.Client().HSet(
			ctx, base+"token:"+session.hash, "last_used_ms", (i+1)*1000,
		).Err(); err != nil {
			t.Fatalf("set last_used_ms for %s: %v", session.id, err)
		}
	}

	result, err := repo.Create(ctx, identityout.CreateRefreshSession{
		SessionID: "ses-4",
		UserID:    userID,
		TokenHash: "hash-4",
		UserAgent: "agent-ses-4",
		IP:        "203.0.113.1",
	})
	if err != nil {
		t.Fatalf("create ses-4: %v", err)
	}
	if result.EvictedCount != 1 {
		t.Fatalf("evicted count = %d, want 1", result.EvictedCount)
	}
	if result.Evicted == nil || result.Evicted.SessionID != "ses-1" {
		t.Fatalf("evicted session = %+v, want ses-1", result.Evicted)
	}

	assertActive(t, repo, "ses-1", false)
	assertActive(t, repo, "ses-2", true)
	assertActive(t, repo, "ses-3", true)
	assertActive(t, repo, "ses-4", true)
}

func TestIntegration_RefreshSessionCapPrunesStaleSetMembers(t *testing.T) {
	client, cfg := newTestRedis(t)
	ctx := context.Background()
	repo := identityredis.NewRefreshSessionRepository(
		client.Infra(), cfg.KeyPrefix, time.Hour, 2,
	)

	base := cfg.KeyPrefix + "identity:refresh:"
	userID := "user-stale"
	for _, session := range []struct {
		id   string
		hash string
	}{{"ses-a", "hash-a"}, {"ses-b", "hash-b"}} {
		if _, err := repo.Create(ctx, identityout.CreateRefreshSession{
			SessionID: session.id,
			UserID:    userID,
			TokenHash: session.hash,
		}); err != nil {
			t.Fatalf("create %s: %v", session.id, err)
		}
	}

	// Expire only the session mapping, leaving its set member behind.
	if err := client.Client().Del(ctx, base+"session:ses-a").Err(); err != nil {
		t.Fatalf("delete session mapping: %v", err)
	}

	result, err := repo.Create(ctx, identityout.CreateRefreshSession{
		SessionID: "ses-c",
		UserID:    userID,
		TokenHash: "hash-c",
	})
	if err != nil {
		t.Fatalf("create ses-c: %v", err)
	}
	if result.EvictedCount != 0 {
		t.Fatalf("evicted count = %d, want 0 (stale member must not count)", result.EvictedCount)
	}

	// The stale set member is pruned, and both live sessions remain.
	member, err := client.Client().SIsMember(ctx, base+"user:"+userID, "ses-a").Result()
	if err != nil {
		t.Fatalf("check stale set member: %v", err)
	}
	if member {
		t.Fatal("stale session ID was not removed from the user set")
	}
	assertActive(t, repo, "ses-b", true)
	assertActive(t, repo, "ses-c", true)
}

func assertActive(
	t *testing.T,
	repo *identityredis.RefreshSessionRepository,
	sessionID string,
	want bool,
) {
	t.Helper()
	active, err := repo.IsSessionActive(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("IsSessionActive(%s): %v", sessionID, err)
	}
	if active != want {
		t.Fatalf("IsSessionActive(%s) = %v, want %v", sessionID, active, want)
	}
}
