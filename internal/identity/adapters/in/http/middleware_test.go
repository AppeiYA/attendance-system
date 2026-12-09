package identityhttp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type stubTokenValidator struct {
	identityout.AccessTokenService
	claims *identityout.AccessTokenClaims
	err    error
}

func (s *stubTokenValidator) ValidateUserToken(
	context.Context,
	string,
) (*identityout.AccessTokenClaims, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.claims, nil
}

type stubUserLookup struct {
	identityout.UsersRepository
	user *identitydomain.User
	err  error
}

func (s *stubUserLookup) GetUserByID(context.Context, string) (*identitydomain.User, error) {
	return s.user, s.err
}

type stubSessionChecker struct {
	identityout.RefreshSessionRepository
	active bool
	err    error
	calls  []string
}

func (s *stubSessionChecker) IsSessionActive(_ context.Context, sessionID string) (bool, error) {
	s.calls = append(s.calls, sessionID)
	return s.active, s.err
}

func newMiddlewareTestRouter(mw *AuthMiddleware) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", mw.RequireUser(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func execProtectedRequest(r *gin.Engine) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer valid-jwt")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRequireUser_SessionRevocation(t *testing.T) {
	now := time.Now().UTC()
	activeUser, err := identitydomain.ReconstituteUser(
		shareddomain.UserIDPrefix+"-1",
		"user@example.com",
		"Grace",
		"Hopper",
		"",
		"$2a$04$hash",
		true,
		true,
		0,
		now,
		now,
	)
	if err != nil {
		t.Fatalf("ReconstituteUser: %v", err)
	}

	claims := &identityout.AccessTokenClaims{
		Subject:   activeUser.ID(),
		Email:     activeUser.Email().Value(),
		Role:      "owner",
		SessionID: "ses-123",
		Type:      "user",
	}

	t.Run("allows request when session is active", func(t *testing.T) {
		sessions := &stubSessionChecker{active: true}
		r := newMiddlewareTestRouter(NewAuthMiddleware(
			&stubTokenValidator{claims: claims},
			&stubUserLookup{user: activeUser},
			sessions,
		))

		rec := execProtectedRequest(r)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if len(sessions.calls) != 1 || sessions.calls[0] != "ses-123" {
			t.Fatalf("unexpected session checks: %v", sessions.calls)
		}
	})

	t.Run("rejects access token with 401 after session is revoked", func(t *testing.T) {
		sessions := &stubSessionChecker{active: false}
		r := newMiddlewareTestRouter(NewAuthMiddleware(
			&stubTokenValidator{claims: claims},
			&stubUserLookup{user: activeUser},
			sessions,
		))

		rec := execProtectedRequest(r)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("rejects access token with stale auth version", func(t *testing.T) {
		staleClaims := *claims
		staleClaims.AuthVersion = 1
		r := newMiddlewareTestRouter(NewAuthMiddleware(
			&stubTokenValidator{claims: &staleClaims},
			&stubUserLookup{user: activeUser},
			&stubSessionChecker{active: true},
		))

		rec := execProtectedRequest(r)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("fails closed with 503 when session store is unavailable", func(t *testing.T) {
		sessions := &stubSessionChecker{err: errors.New("redis down")}
		r := newMiddlewareTestRouter(NewAuthMiddleware(
			&stubTokenValidator{claims: claims},
			&stubUserLookup{user: activeUser},
			sessions,
		))

		rec := execProtectedRequest(r)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})
}
