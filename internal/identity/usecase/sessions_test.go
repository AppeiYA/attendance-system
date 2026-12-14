package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
)

func sessionsFixture(count int) []identityout.RefreshSessionInfo {
	base := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	sessions := make([]identityout.RefreshSessionInfo, 0, count)
	for i := 0; i < count; i++ {
		sessions = append(sessions, identityout.RefreshSessionInfo{
			SessionID:  fmt.Sprintf("ses-%02d", i),
			TenantID:   uuid.MustParse("8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b"),
			CreatedAt:  base.Add(time.Duration(i) * time.Minute),
			LastUsedAt: base.Add(time.Duration(i) * time.Minute),
		})
	}
	return sessions
}

func newSessionsUsecase(repo *stubSessionsRepo) *listSessionsUsecase {
	return &listSessionsUsecase{d: &deps{
		cfg:          Config{MaxActiveSessions: 5},
		Dependencies: Dependencies{Sessions: repo},
	}}
}

func TestListSessionsCapsAtFive(t *testing.T) {
	t.Parallel()

	repo := &stubSessionsRepo{
		listFn: func(context.Context, string) ([]identityout.RefreshSessionInfo, error) {
			return sessionsFixture(12), nil
		},
	}

	result, err := newSessionsUsecase(repo).Execute(context.Background(), "user-1", "")
	if err != nil {
		t.Fatalf("Execute() unexpected error = %v", err)
	}
	if len(result.Sessions) != 5 {
		t.Fatalf("sessions = %d, want 5", len(result.Sessions))
	}
	if result.Sessions[0].ID != "ses-00" {
		t.Errorf("first session = %q, want ses-00", result.Sessions[0].ID)
	}
}

func TestListSessionsMarksCurrent(t *testing.T) {
	t.Parallel()

	sessions := sessionsFixture(3)
	repo := &stubSessionsRepo{
		listFn: func(context.Context, string) ([]identityout.RefreshSessionInfo, error) {
			return sessions, nil
		},
	}

	result, err := newSessionsUsecase(repo).Execute(context.Background(), "user-1", sessions[1].SessionID)
	if err != nil {
		t.Fatalf("Execute() unexpected error = %v", err)
	}
	if len(result.Sessions) != 3 {
		t.Fatalf("sessions = %d, want 3", len(result.Sessions))
	}
	if !result.Sessions[1].Current {
		t.Errorf("session %q must be marked current", result.Sessions[1].ID)
	}
	if result.Sessions[0].Current || result.Sessions[2].Current {
		t.Error("only the requested session must be marked current")
	}
}

func TestListSessionsRepositoryError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("store failed")
	repo := &stubSessionsRepo{
		listFn: func(context.Context, string) ([]identityout.RefreshSessionInfo, error) {
			return nil, repoErr
		},
	}

	_, err := newSessionsUsecase(repo).Execute(context.Background(), "user-1", "")
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want %v", err, repoErr)
	}
}
