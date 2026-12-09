package identityhttp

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

	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
)

type spyLoginUseCase struct {
	calls []identityin.LoginRequest
	fn    func(ctx context.Context, req identityin.LoginRequest) (*identityin.LoginResponse, error)
}

func (s *spyLoginUseCase) Execute(
	ctx context.Context,
	req identityin.LoginRequest,
) (*identityin.LoginResponse, error) {
	s.calls = append(s.calls, req)
	if s.fn != nil {
		return s.fn(ctx, req)
	}
	return &identityin.LoginResponse{
		Tokens: &identityin.TokenResponse{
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

func newLoginTestRouter(
	loginUC identityin.LoginUseCase,
	ipLimiter *ratelimit.Limiter,
	loginAttemptLimiter *ratelimit.Limiter,
	cfg *config.RateLimitConfig,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(
		&identityin.PortIn{Login: loginUC},
		NewAuthMiddleware(nil, nil, nil),
		ipLimiter,
		loginAttemptLimiter,
		cfg,
	)
	handler.RegisterRoutes(router.Group("/api/v1"))
	return router
}

func postLogin(router *gin.Engine, ip string, payload any) *httptest.ResponseRecorder {
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.RemoteAddr = ip + ":12345"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestLogin_IPPlusEmailLimiterRunsBeforeUseCase(t *testing.T) {
	t.Run("blocks threshold-crossing request before reaching Login.Execute and counts successes", func(t *testing.T) {
		redisClient := newFakeRedisClient()
		ipLimiter := ratelimit.New(newFakeRedisClient(), "test:", ratelimit.WithFailOpen())
		attemptLimiter := ratelimit.New(redisClient, "test:", ratelimit.WithFailClosed())
		loginUC := &spyLoginUseCase{
			fn: func(_ context.Context, req identityin.LoginRequest) (*identityin.LoginResponse, error) {
				if req.Password == "wrong-password" {
					return nil, identityout.ErrInvalidCredentials
				}
				return &identityin.LoginResponse{
					Tokens: &identityin.TokenResponse{AccessToken: "ok", RefreshToken: "ref"},
				}, nil
			},
		}

		// High IP limit isolates the IP+email bucket at LoginLimit = 2.
		// Wait: both use LoginLimit in Handler, so pass nil ipLimiter to isolate the IP+email bucket directly.
		_ = ipLimiter
		router := newLoginTestRouter(loginUC, nil, attemptLimiter, &config.RateLimitConfig{
			LoginLimit:  2,
			LoginWindow: time.Minute,
		})

		// 1st attempt: invalid credentials -> reaches use case.
		rec := postLogin(router, "192.0.2.10", map[string]string{
			"email": "user@example.com", "password": "wrong-password",
		})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("1st attempt status = %d, want 401", rec.Code)
		}

		// 2nd attempt: valid credentials -> reaches use case and still consumes the IP+email bucket.
		rec = postLogin(router, "192.0.2.10", map[string]string{
			"email": "USER@example.com", "password": "correct-password",
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("2nd attempt status = %d, want 200", rec.Code)
		}

		// 3rd attempt (threshold-crossing, even with valid credentials): blocked BEFORE Login.Execute.
		rec = postLogin(router, "192.0.2.10", map[string]string{
			"email": "user@example.com", "password": "correct-password",
		})
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("3rd attempt status = %d, want 429", rec.Code)
		}
		if rec.Header().Get("Retry-After") == "" {
			t.Fatal("expected Retry-After header on 429 response")
		}
		if len(loginUC.calls) != 2 {
			t.Fatalf("expected Login.Execute to be called twice (not on threshold-crossing 3rd request), got %d", len(loginUC.calls))
		}

		// A different email from the same IP uses a distinct IP+email bucket and still succeeds.
		rec = postLogin(router, "192.0.2.10", map[string]string{
			"email": "other@example.com", "password": "correct-password",
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("other email status = %d, want 200", rec.Code)
		}
		if len(loginUC.calls) != 3 {
			t.Fatalf("expected 3 total Login.Execute calls, got %d", len(loginUC.calls))
		}
	})

	t.Run("fails closed before Login.Execute when login-attempt limiter errors", func(t *testing.T) {
		downRedis := &fakeRedisClient{err: errors.New("redis unavailable")}
		ipLimiter := ratelimit.New(downRedis, "test:", ratelimit.WithFailOpen())
		attemptLimiter := ratelimit.New(downRedis, "test:", ratelimit.WithFailClosed())
		loginUC := &spyLoginUseCase{}

		router := newLoginTestRouter(loginUC, ipLimiter, attemptLimiter, &config.RateLimitConfig{
			LoginLimit:  5,
			LoginWindow: time.Minute,
		})

		rec := postLogin(router, "192.0.2.10", map[string]string{
			"email": "user@example.com", "password": "correct-password",
		})
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
		if len(loginUC.calls) != 0 {
			t.Fatalf("expected 0 Login.Execute calls when limiter fails closed, got %d", len(loginUC.calls))
		}
	})

	t.Run("validation errors return 400 without consuming login-attempt quota", func(t *testing.T) {
		redisClient := newFakeRedisClient()
		attemptLimiter := ratelimit.New(redisClient, "test:", ratelimit.WithFailClosed())
		loginUC := &spyLoginUseCase{}

		router := newLoginTestRouter(loginUC, nil, attemptLimiter, &config.RateLimitConfig{
			LoginLimit:  1,
			LoginWindow: time.Minute,
		})

		rec := postLogin(router, "192.0.2.10", map[string]string{
			"email": "not-an-email", "password": "",
		})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid body status = %d, want 400", rec.Code)
		}
		if len(redisClient.counts) != 0 {
			t.Fatalf("expected no rate-limit keys written for invalid payload, got %v", redisClient.counts)
		}
		if len(loginUC.calls) != 0 {
			t.Fatalf("expected 0 Login.Execute calls, got %d", len(loginUC.calls))
		}
	})
}
