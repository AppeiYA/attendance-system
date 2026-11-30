package ratelimit

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// fakeClient records the keys used by the limiter. err makes it a failing
// client for the fail-open/fail-closed tests.
type fakeClient struct {
	keys []string
	err  error
}

func (f *fakeClient) Get(context.Context, string) ([]byte, error) {
	return nil, f.err
}

func (f *fakeClient) Set(context.Context, string, []byte, time.Duration) error {
	return f.err
}

func (f *fakeClient) Delete(context.Context, string) error {
	return f.err
}

func (f *fakeClient) Incr(context.Context, string) (int64, error) {
	return 0, f.err
}

func (f *fakeClient) Eval(
	_ context.Context,
	_ string,
	keys []string,
	_ ...any,
) (any, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.keys = append(f.keys, keys[0])
	return []any{int64(1), int64(60_000)}, nil
}

func (f *fakeClient) Scan(context.Context, string, int64) ([]string, error) {
	return nil, f.err
}

func TestLimiterScopesProduceDifferentKeys(t *testing.T) {
	client := &fakeClient{}
	limiter := New(client, "dev:")
	tenantA := tenantctx.WithTenant(context.Background(), uuid.New())
	tenantB := tenantctx.WithTenant(context.Background(), uuid.New())

	cases := []struct {
		name  string
		ctx   context.Context
		scope Scope
		in    Input
	}{
		{name: "ip", ctx: context.Background(), scope: ScopeIP, in: Input{IP: "192.0.2.10"}},
		{name: "tenant-a", ctx: tenantA, scope: ScopeTenant},
		{name: "tenant-b", ctx: tenantB, scope: ScopeTenant},
		{name: "user-a1", ctx: tenantA, scope: ScopeUser, in: Input{UserID: "user-1"}},
		{name: "user-a2", ctx: tenantA, scope: ScopeUser, in: Input{UserID: "user-2"}},
		{name: "user-b1", ctx: tenantB, scope: ScopeUser, in: Input{UserID: "user-1"}},
		{name: "login-a", ctx: context.Background(), scope: ScopeLoginAttempt,
			in: Input{IP: "192.0.2.10", Email: " Person@Example.com "}},
		{name: "login-b", ctx: context.Background(), scope: ScopeLoginAttempt,
			in: Input{IP: "192.0.2.10", Email: "other@example.com"}},
	}

	seen := make(map[string]string, len(cases))
	keyPattern := regexp.MustCompile(`^dev:rate-limit:check:(ip|tenant|user|login-attempt):[0-9a-f]{64}$`)
	for _, tc := range cases {
		if _, err := limiter.Check(tc.ctx, "check", tc.scope, tc.in, 5, time.Minute); err != nil {
			t.Fatalf("%s: Check: %v", tc.name, err)
		}
		key := client.keys[len(client.keys)-1]
		if !keyPattern.MatchString(key) {
			t.Errorf("%s: key %q does not match expected layout", tc.name, key)
		}
		if previous, exists := seen[key]; exists {
			t.Errorf("%s and %s share key %q", previous, tc.name, key)
		}
		seen[key] = tc.name
	}
}

func TestLimiterTenantScopesRequireTenant(t *testing.T) {
	limiter := New(&fakeClient{}, "")
	for _, scope := range []Scope{ScopeTenant, ScopeUser} {
		_, err := limiter.Check(
			context.Background(), "check", scope,
			Input{UserID: "user-1"}, 5, time.Minute,
		)
		if !errors.Is(err, ErrNoTenantContext) {
			t.Errorf("%s: error = %v, want ErrNoTenantContext", scope, err)
		}
	}
}

func TestLimiterFailOpenAndFailClosed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	down := &fakeClient{err: errors.New("redis down")}
	ctx := tenantctx.WithTenant(context.Background(), uuid.New())

	open := New(down, "", WithFailOpen())
	closed := New(down, "", WithFailClosed())

	router := gin.New()
	if err := ConfigureTrustedProxies(router, nil); err != nil {
		t.Fatal(err)
	}
	router.GET("/open", open.IPMiddleware("check", 1, time.Minute),
		func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/closed", closed.TenantMiddleware("check", 1, time.Minute),
		func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, tc := range []struct {
		path string
		want int
	}{
		{path: "/open", want: http.StatusOK},
		{path: "/closed", want: http.StatusServiceUnavailable},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req = req.WithContext(ctx)
		req.RemoteAddr = "192.0.2.10:1234"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: status = %d, want %d", tc.path, rec.Code, tc.want)
		}
	}
}

func TestLimiterWithFailClosedFlag(t *testing.T) {
	if !(New(&fakeClient{}, "").failOpen) {
		t.Error("default limiter must fail open")
	}
	if New(&fakeClient{}, "", WithFailClosed()).failOpen {
		t.Error("WithFailClosed must disable fail-open")
	}
}

func TestConfigureTrustedProxies_UntrustedHeaderIgnored(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// No TRUSTED_PROXIES configured: a fresh engine must not trust XFF.
	router, err := NewEngine(config.RateLimitConfig{})
	if err != nil {
		t.Fatal(err)
	}
	router.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })

	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.5")
	req.RemoteAddr = "192.0.2.10:1234"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if got := rec.Body.String(); got != "192.0.2.10" {
		t.Errorf("ClientIP = %q, want 192.0.2.10 (spoof ignored)", got)
	}
}

func TestConfigureTrustedProxies_ConfiguredProxyHonored(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err := ConfigureTrustedProxies(router, []string{"192.0.2.10"}); err != nil {
		t.Fatal(err)
	}
	router.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })

	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.5")
	req.RemoteAddr = "192.0.2.10:1234"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if got := rec.Body.String(); got != "203.0.113.5" {
		t.Errorf("ClientIP = %q, want 203.0.113.5 through a trusted proxy", got)
	}
}
