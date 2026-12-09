package platformhttp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type stubPlatformTokenValidator struct {
	platformout.AccessTokenService
	claims *platformout.AccessTokenClaims
	err    error
}

func (s *stubPlatformTokenValidator) ValidatePlatformToken(
	context.Context,
	string,
) (*platformout.AccessTokenClaims, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.claims, nil
}

type stubPlatformUserLookup struct {
	platformout.PlatformUsersRepository
	user *platformdomain.PlatformUser
	err  error
}

func (s *stubPlatformUserLookup) GetByID(context.Context, string) (*platformdomain.PlatformUser, error) {
	return s.user, s.err
}

type stubPlatformSessionChecker struct {
	platformout.RefreshSessionRepository
	active bool
	err    error
	calls  []string
}

func (s *stubPlatformSessionChecker) IsSessionActive(_ context.Context, sessionID string) (bool, error) {
	s.calls = append(s.calls, sessionID)
	return s.active, s.err
}

func newPlatformMiddlewareTestRouter(mw *AuthMiddleware) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", mw.RequirePlatform(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func execPlatformProtectedRequest(r *gin.Engine) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer valid-platform-jwt")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRequirePlatform_SessionRevocation(t *testing.T) {
	now := time.Now().UTC()
	activeUser, err := platformdomain.ReconstitutePlatformUser(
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

	claims := &platformout.AccessTokenClaims{
		Subject:   activeUser.ID(),
		Email:     activeUser.Email().Value(),
		Role:      "platform",
		SessionID: "ses-platform-1",
		Type:      "platform",
	}

	t.Run("allows request when session is active", func(t *testing.T) {
		sessions := &stubPlatformSessionChecker{active: true}
		r := newPlatformMiddlewareTestRouter(NewAuthMiddleware(
			&stubPlatformTokenValidator{claims: claims},
			&stubPlatformUserLookup{user: activeUser},
			sessions,
		))

		rec := execPlatformProtectedRequest(r)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if len(sessions.calls) != 1 || sessions.calls[0] != "ses-platform-1" {
			t.Fatalf("unexpected session checks: %v", sessions.calls)
		}
	})

	t.Run("rejects access token with 401 after session is revoked", func(t *testing.T) {
		sessions := &stubPlatformSessionChecker{active: false}
		r := newPlatformMiddlewareTestRouter(NewAuthMiddleware(
			&stubPlatformTokenValidator{claims: claims},
			&stubPlatformUserLookup{user: activeUser},
			sessions,
		))

		rec := execPlatformProtectedRequest(r)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("fails closed with 503 when session store is unavailable", func(t *testing.T) {
		sessions := &stubPlatformSessionChecker{err: errors.New("redis down")}
		r := newPlatformMiddlewareTestRouter(NewAuthMiddleware(
			&stubPlatformTokenValidator{claims: claims},
			&stubPlatformUserLookup{user: activeUser},
			sessions,
		))

		rec := execPlatformProtectedRequest(r)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})
}
