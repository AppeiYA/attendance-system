package platformhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
)

type spyPlatformLoginUseCase struct {
	calls []platformin.LoginRequest
	fn    func(ctx context.Context, req platformin.LoginRequest) (*platformin.LoginResponse, error)
}

func (s *spyPlatformLoginUseCase) Execute(
	ctx context.Context,
	req platformin.LoginRequest,
) (*platformin.LoginResponse, error) {
	s.calls = append(s.calls, req)
	if s.fn != nil {
		return s.fn(ctx, req)
	}
	return &platformin.LoginResponse{
		Tokens: &platformin.TokenResponse{
			AccessToken:  "access",
			RefreshToken: "refresh",
			TokenType:    "Bearer",
			ExpiresIn:    900,
		},
	}, nil
}

type fakeRedisClient struct {
	mu     sync.Mutex
	counts map[string]int64
	err    error
}

var _ sharedredis.Client = (*fakeRedisClient)(nil)

func newFakeRedisClient() *fakeRedisClient {
	return &fakeRedisClient{counts: make(map[string]int64)}
}

func (f *fakeRedisClient) Get(context.Context, string) ([]byte, error) { return nil, f.err }
func (f *fakeRedisClient) Set(context.Context, string, []byte, time.Duration) error {
	return f.err
}
func (f *fakeRedisClient) Delete(context.Context, string) error        { return f.err }
func (f *fakeRedisClient) Incr(context.Context, string) (int64, error) { return 0, f.err }
func (f *fakeRedisClient) Scan(context.Context, string, int64) ([]string, error) {
	return nil, f.err
}

func (f *fakeRedisClient) Eval(
	_ context.Context,
	_ string,
	keys []string,
	_ ...any,
) (any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	f.counts[keys[0]]++
	return []any{f.counts[keys[0]], int64(60_000)}, nil
}

func newPlatformLoginTestRouter(
	loginUC platformin.LoginUseCase,
	ipLimiter *ratelimit.Limiter,
	loginAttemptLimiter *ratelimit.Limiter,
	cfg *config.RateLimitConfig,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	allowlist, _ := NewIPAllowlist(nil)
	handler := NewHandler(
		&platformin.PortIn{Login: loginUC},
		NewAuthMiddleware(nil, nil, nil),
		allowlist,
		ipLimiter,
		loginAttemptLimiter,
		cfg,
	)
	handler.RegisterRoutes(router.Group("/api/v1"))
	return router
}

func postPlatformLogin(router *gin.Engine, ip string, payload any) *httptest.ResponseRecorder {
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/auth/login", bytes.NewReader(body))
	req.RemoteAddr = ip + ":12345"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestPlatformLogin_IPPlusEmailLimiterRunsBeforeUseCase(t *testing.T) {
	t.Run("blocks threshold-crossing request before reaching Login.Execute and counts successes", func(t *testing.T) {
		redisClient := newFakeRedisClient()
		attemptLimiter := ratelimit.New(redisClient, "test:", ratelimit.WithFailClosed())
		loginUC := &spyPlatformLoginUseCase{
			fn: func(_ context.Context, req platformin.LoginRequest) (*platformin.LoginResponse, error) {
				if req.Password == "wrong-password" {
					return nil, platformout.ErrInvalidCredentials
				}
				return &platformin.LoginResponse{
					Tokens: &platformin.TokenResponse{AccessToken: "ok", RefreshToken: "ref"},
				}, nil
			},
		}

		router := newPlatformLoginTestRouter(loginUC, nil, attemptLimiter, &config.RateLimitConfig{
			PlatformLoginLimit:  2,
			PlatformLoginWindow: time.Minute,
		})

		rec := postPlatformLogin(router, "192.0.2.10", map[string]string{
			"email": "admin@example.com", "password": "wrong-password",
		})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("1st attempt status = %d, want 401", rec.Code)
		}

		rec = postPlatformLogin(router, "192.0.2.10", map[string]string{
			"email": "ADMIN@example.com", "password": "correct-password",
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("2nd attempt status = %d, want 200", rec.Code)
		}

		rec = postPlatformLogin(router, "192.0.2.10", map[string]string{
			"email": "admin@example.com", "password": "correct-password",
		})
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("3rd attempt status = %d, want 429", rec.Code)
		}
		if rec.Header().Get("Retry-After") == "" {
			t.Fatal("expected Retry-After header on 429 response")
		}
		if len(loginUC.calls) != 2 {
			t.Fatalf("expected 2 Login.Execute calls, got %d", len(loginUC.calls))
		}
	})

	t.Run("fails closed before Login.Execute when login-attempt limiter errors", func(t *testing.T) {
		downRedis := &fakeRedisClient{err: errors.New("redis unavailable")}
		ipLimiter := ratelimit.New(downRedis, "test:", ratelimit.WithFailOpen())
		attemptLimiter := ratelimit.New(downRedis, "test:", ratelimit.WithFailClosed())
		loginUC := &spyPlatformLoginUseCase{}

		router := newPlatformLoginTestRouter(loginUC, ipLimiter, attemptLimiter, &config.RateLimitConfig{
			PlatformLoginLimit:  3,
			PlatformLoginWindow: time.Minute,
		})

		rec := postPlatformLogin(router, "192.0.2.10", map[string]string{
			"email": "admin@example.com", "password": "correct-password",
		})
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
		if len(loginUC.calls) != 0 {
			t.Fatalf("expected 0 Login.Execute calls when limiter fails closed, got %d", len(loginUC.calls))
		}
	})
}
