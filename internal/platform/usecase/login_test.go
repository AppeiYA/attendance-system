package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type stubPlatformUsersRepo struct {
	platformout.PlatformUsersRepository
	getByEmail func(ctx context.Context, email string) (*platformdomain.PlatformUser, error)
}

func (r *stubPlatformUsersRepo) GetByEmail(ctx context.Context, email string) (*platformdomain.PlatformUser, error) {
	return r.getByEmail(ctx, email)
}

type stubPlatformSessionsRepo struct {
	platformout.RefreshSessionRepository
	created []platformout.CreateRefreshSession
	revoked []string
	events  *[]string
}

func (r *stubPlatformSessionsRepo) Create(
	_ context.Context,
	session platformout.CreateRefreshSession,
) (*platformout.CreateResult, error) {
	if r.events != nil {
		*r.events = append(*r.events, "sessions.create")
	}
	r.created = append(r.created, session)
	return &platformout.CreateResult{}, nil
}

func (r *stubPlatformSessionsRepo) Revoke(_ context.Context, tokenHash string) error {
	if r.events != nil {
		*r.events = append(*r.events, "sessions.revoke")
	}
	r.revoked = append(r.revoked, tokenHash)
	return nil
}

type stubPlatformTokenService struct {
	platformout.AccessTokenService
	generateFn func(ctx context.Context, claims platformout.AccessTokenClaims) (*platformout.AccessToken, error)
	events     *[]string
}

func (s *stubPlatformTokenService) GeneratePlatformToken(
	ctx context.Context,
	claims platformout.AccessTokenClaims,
) (*platformout.AccessToken, error) {
	if s.events != nil {
		*s.events = append(*s.events, "tokens.generate")
	}
	if s.generateFn != nil {
		return s.generateFn(ctx, claims)
	}
	return &platformout.AccessToken{Value: "platform-jwt", ExpiresIn: 900}, nil
}

type stubPlatformOpaqueTokens struct{}

func (g *stubPlatformOpaqueTokens) Generate() (string, error) { return "raw-refresh", nil }
func (g *stubPlatformOpaqueTokens) Hash(token string) string  { return "hash:" + token }

type stubPlatformIDGen struct{}

func (g *stubPlatformIDGen) GenerateID(prefix string) (string, error) { return prefix + "-1", nil }

type stubPlatformHasher struct {
	hashErr   error
	emptyHash bool
}

func (h *stubPlatformHasher) HashPassword(password string) (string, error) {
	if h.hashErr != nil {
		return "", h.hashErr
	}
	if h.emptyHash {
		return "", nil
	}
	return "hashed:" + password, nil
}
func (h *stubPlatformHasher) ComparePassword(_, _ string) error { return nil }

func mustNewPlatformUseCases(t *testing.T, dependencies Dependencies) *platformin.PortIn {
	t.Helper()
	portIn, err := New(dependencies)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return portIn
}

type noopPlatformAudit struct{}

func (a *noopPlatformAudit) Record(context.Context, *platformdomain.AuditLog) error { return nil }

func TestPlatformLogin_TokenIssuanceOrderingAndFailures(t *testing.T) {
	now := time.Now().UTC()
	user, err := platformdomain.ReconstitutePlatformUser(
		shareddomain.PlatformUserIDPrefix+"-1",
		"admin@example.com",
		"Admin",
		"$2a$04$hash",
		true,
		now,
		now,
	)
	if err != nil {
		t.Fatalf("ReconstitutePlatformUser: %v", err)
	}

	t.Run("signs access token before persisting refresh session", func(t *testing.T) {
		var events []string
		sessions := &stubPlatformSessionsRepo{events: &events}
		tokens := &stubPlatformTokenService{events: &events}

		portIn := mustNewPlatformUseCases(t, Dependencies{
			Users: &stubPlatformUsersRepo{
				getByEmail: func(context.Context, string) (*platformdomain.PlatformUser, error) {
					return user, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &stubPlatformHasher{},
			OpaqueTokens: &stubPlatformOpaqueTokens{},
			IDs:          &stubPlatformIDGen{},
			Audit:        &noopPlatformAudit{},
		})

		if _, err := portIn.Login.Execute(context.Background(), platformin.LoginRequest{
			Email:    "admin@example.com",
			Password: "correct",
		}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(events) != 2 || events[0] != "tokens.generate" || events[1] != "sessions.create" {
			t.Fatalf("expected [tokens.generate sessions.create], got %v", events)
		}
	})

	t.Run("signing failure does not persist or orphan a refresh session", func(t *testing.T) {
		signErr := errors.New("signing failed")
		var events []string
		sessions := &stubPlatformSessionsRepo{events: &events}
		tokens := &stubPlatformTokenService{
			events: &events,
			generateFn: func(context.Context, platformout.AccessTokenClaims) (*platformout.AccessToken, error) {
				return nil, signErr
			},
		}

		portIn := mustNewPlatformUseCases(t, Dependencies{
			Users: &stubPlatformUsersRepo{
				getByEmail: func(context.Context, string) (*platformdomain.PlatformUser, error) {
					return user, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &stubPlatformHasher{},
			OpaqueTokens: &stubPlatformOpaqueTokens{},
			IDs:          &stubPlatformIDGen{},
			Audit:        &noopPlatformAudit{},
		})

		resp, err := portIn.Login.Execute(context.Background(), platformin.LoginRequest{
			Email:    "admin@example.com",
			Password: "correct",
		})
		if !errors.Is(err, signErr) {
			t.Fatalf("expected %v, got %v", signErr, err)
		}
		if resp != nil {
			t.Fatalf("expected nil response, got %+v", resp)
		}
		if len(sessions.created) != 0 || len(sessions.revoked) != 0 {
			t.Fatalf("expected no session create/revoke, got created=%d revoked=%d", len(sessions.created), len(sessions.revoked))
		}
	})
}

func TestPlatformNew_DummyHashSetupFailsClosed(t *testing.T) {
	t.Run("nil hasher returns error", func(t *testing.T) {
		portIn, err := New(Dependencies{})
		if err == nil {
			t.Fatal("expected error when Hasher is nil")
		}
		if portIn != nil {
			t.Fatalf("expected nil PortIn, got %+v", portIn)
		}
	})

	t.Run("hashing error surfaces at startup", func(t *testing.T) {
		hashErr := errors.New("bcrypt entropy exhausted")
		portIn, err := New(Dependencies{
			Hasher: &stubPlatformHasher{hashErr: hashErr},
		})
		if !errors.Is(err, hashErr) {
			t.Fatalf("expected %v, got %v", hashErr, err)
		}
		if portIn != nil {
			t.Fatalf("expected nil PortIn, got %+v", portIn)
		}
	})

	t.Run("empty hash surfaces at startup", func(t *testing.T) {
		portIn, err := New(Dependencies{
			Hasher: &stubPlatformHasher{emptyHash: true},
		})
		if err == nil {
			t.Fatal("expected error when HashPassword returns empty string")
		}
		if portIn != nil {
			t.Fatalf("expected nil PortIn, got %+v", portIn)
		}
	})
}
