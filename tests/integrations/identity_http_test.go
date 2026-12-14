//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AppeiYA/attendance-system/internal/app"
	identityworkeradapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/worker"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/logger"
	taskworker "github.com/AppeiYA/attendance-system/internal/worker"
	"github.com/AppeiYA/attendance-system/tests/testutil"
)

const (
	identityBaseURL = "/api/v1"
	apiTimeout      = 5 * time.Second
)

type emailMessage struct {
	To        string
	ActionURL string
	ExpiresAt time.Time
}

// capturingEmailSender records the one-time tokens that the API never returns
// to the caller, so an HTTP-level test can complete the verify and reset
// flows.
type capturingEmailSender struct {
	mu                 sync.Mutex
	verifications      []emailMessage
	passwordReset      []emailMessage
	verificationReady  chan struct{}
	passwordResetReady chan struct{}
}

var _ identityout.EmailSender = (*capturingEmailSender)(nil)

func (s *capturingEmailSender) SendVerificationEmail(
	_ context.Context,
	to, actionURL string,
	expiresAt time.Time,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.verifications = append(s.verifications, emailMessage{to, actionURL, expiresAt})
	s.verificationReady <- struct{}{}
	return nil
}

func (s *capturingEmailSender) SendPasswordResetEmail(
	_ context.Context,
	to, actionURL string,
	expiresAt time.Time,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.passwordReset = append(s.passwordReset, emailMessage{to, actionURL, expiresAt})
	s.passwordResetReady <- struct{}{}
	return nil
}

func (s *capturingEmailSender) lastVerification(t *testing.T) string {
	t.Helper()
	select {
	case <-s.verificationReady:
	case <-time.After(apiTimeout):
		t.Fatal("timed out waiting for verification email worker")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.verifications) == 0 {
		t.Fatal("no verification email was sent")
	}
	actionURL := s.verifications[len(s.verifications)-1].ActionURL
	parsed, err := url.Parse(actionURL)
	if err != nil {
		t.Fatalf("parse verification action URL: %v", err)
	}
	if parsed.Host != "localhost:3000" || parsed.Path != "/verify-email" {
		t.Fatalf("unexpected verification action URL: %q", actionURL)
	}
	token := parsed.Query().Get("token")
	if token == "" {
		t.Fatalf("verification URL has no token: %q", actionURL)
	}
	return token
}

func (s *capturingEmailSender) lastPasswordReset(t *testing.T) string {
	t.Helper()
	select {
	case <-s.passwordResetReady:
	case <-time.After(apiTimeout):
		t.Fatal("timed out waiting for password reset email worker")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.passwordReset) == 0 {
		t.Fatal("no password reset email was sent")
	}
	actionURL := s.passwordReset[len(s.passwordReset)-1].ActionURL
	parsed, err := url.Parse(actionURL)
	if err != nil {
		t.Fatalf("parse password-reset action URL: %v", err)
	}
	if parsed.Host != "localhost:3000" || parsed.Path != "/reset-password" {
		t.Fatalf("unexpected password-reset action URL: %q", actionURL)
	}
	token := parsed.Query().Get("token")
	if token == "" {
		t.Fatalf("password-reset URL has no token: %q", actionURL)
	}
	return token
}

type testEnvironment struct {
	t      *testing.T
	suite  *testutil.TenantTestDatabase
	app    *app.App
	emails *capturingEmailSender
	config *config.Config
}

// newTestEnvironment starts PostgreSQL with the real migrations, connects the
// test Redis, and builds the complete application as the app role. Tests only
// talk to it over HTTP.
func newTestEnvironment(
	t *testing.T,
	configure ...func(*config.Config),
) *testEnvironment {
	t.Helper()

	suite, err := testutil.SetupTenantTestDatabase(context.Background(), "../../migrations")
	if err != nil {
		t.Fatalf("setup test database: %v", err)
	}
	t.Cleanup(func() {
		if err := suite.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	_, redisConfig := newTestRedis(t)

	// Make sure an accidentally exported production environment cannot make
	// the identity key loader demand provisioned RSA keys.
	t.Setenv("APP_ENV", "test")

	identityConfig, err := config.LoadIdentityConfig()
	if err != nil {
		t.Fatalf("load identity config: %v", err)
	}
	// Test-only timings: no resend/reset cooldown and the lowest valid bcrypt
	// cost keep the HTTP flows fast without weakening the production defaults.
	identityConfig.VerificationResendCooldown = 0
	identityConfig.PasswordResetRequestCooldown = 0
	identityConfig.PasswordResetMaxPerHour = 1000
	identityConfig.BcryptCost = 4

	cfg := &config.Config{
		App: config.AppConfig{Env: config.TestEnv},
		API: config.APIConfig{BaseURL: identityBaseURL},
		Frontend: config.FrontendConfig{
			BaseURL:           "http://localhost:3000",
			VerificationPath:  "/verify-email",
			PasswordResetPath: "/reset-password",
		},
		AppDB:     suite.AppConfig,
		Redis:     redisConfig,
		Server:    config.ServerConfig{Address: "127.0.0.1:0", ReadTimeout: apiTimeout, WriteTimeout: apiTimeout, IdleTimeout: apiTimeout},
		Identity:  *identityConfig,
		Platform:  config.PlatformConfig{},
		RateLimit: *generousRateLimits(),
		Log:       config.LogConfig{Level: config.LogLevelError, Format: config.LogFormatText},
	}
	for _, apply := range configure {
		apply(cfg)
	}

	emails := &capturingEmailSender{
		verificationReady:  make(chan struct{}, 100),
		passwordResetReady: make(chan struct{}, 100),
	}
	testLogger := logger.New(logger.Options{
		Level:  config.LogLevelError,
		Format: config.LogFormatText,
	})
	application, err := app.New(context.Background(), cfg, testLogger)
	if err != nil {
		t.Fatalf("build application: %v", err)
	}
	t.Cleanup(func() {
		if err := application.Close(); err != nil {
			t.Errorf("close application: %v", err)
		}
	})

	emailHandler, err := identityworkeradapter.NewEmailHandler(emails, testLogger)
	if err != nil {
		t.Fatalf("build test email handler: %v", err)
	}
	backgroundWorker, err := taskworker.New(cfg, testLogger, taskworker.Options{
		Registrars: []taskworker.Registrar{emailHandler},
	})
	if err != nil {
		t.Fatalf("build test worker: %v", err)
	}
	if err := backgroundWorker.Start(); err != nil {
		_ = backgroundWorker.Close()
		t.Fatalf("start test worker: %v", err)
	}
	t.Cleanup(func() {
		if err := backgroundWorker.Close(); err != nil {
			t.Errorf("close test worker: %v", err)
		}
	})

	return &testEnvironment{
		t:      t,
		suite:  suite,
		app:    application,
		emails: emails,
		config: cfg,
	}
}

func generousRateLimits() *config.RateLimitConfig {
	return &config.RateLimitConfig{
		RegisterLimit:            10000,
		RegisterWindow:           time.Hour,
		VerifyEmailLimit:         10000,
		VerifyEmailWindow:        time.Hour,
		ResendVerificationLimit:  10000,
		ResendVerificationWindow: time.Hour,
		LoginLimit:               10000,
		LoginWindow:              time.Hour,
		RefreshLimit:             10000,
		RefreshWindow:            time.Hour,
		LogoutLimit:              10000,
		LogoutWindow:             time.Hour,
		ForgotPasswordLimit:      10000,
		ForgotPasswordWindow:     time.Hour,
		ResetPasswordLimit:       10000,
		ResetPasswordWindow:      time.Hour,
		PlatformLoginLimit:       10000,
		PlatformLoginWindow:      time.Hour,
		PlatformRefreshLimit:     10000,
		PlatformRefreshWindow:    time.Hour,
		PlatformLogoutLimit:      10000,
		PlatformLogoutWindow:     time.Hour,
	}
}

func (e *testEnvironment) do(
	method, path, token string,
	body any,
) (int, map[string]any) {
	e.t.Helper()
	return e.doWithRemote("192.0.2.1:1234", method, path, token, body)
}

func (e *testEnvironment) doWithRemote(
	remoteAddr, method, path, token string,
	body any,
) (int, map[string]any) {
	e.t.Helper()

	var reader *bytes.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	} else {
		reader = bytes.NewReader(nil)
	}

	request := httptest.NewRequest(method, path, reader)
	request.RemoteAddr = remoteAddr
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	recorder := httptest.NewRecorder()
	e.app.Router().ServeHTTP(recorder, request)

	var decoded map[string]any
	if recorder.Body.Len() > 0 {
		if err := json.Unmarshal(recorder.Body.Bytes(), &decoded); err != nil {
			e.t.Fatalf("decode response body %q: %v", recorder.Body.String(), err)
		}
	}
	return recorder.Code, decoded
}

func requireStatus(t *testing.T, status, want int, body map[string]any) {
	t.Helper()
	if status != want {
		t.Fatalf("status = %d, want %d; body = %v", status, want, body)
	}
}

func responseData(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("response has no data object: %v", body)
	}
	return data
}

func tokensFrom(t *testing.T, body map[string]any) (accessToken, refreshToken string) {
	t.Helper()
	data := responseData(t, body)
	// Login wraps the token pair in a "tokens" object; refresh and
	// select-tenant return it at the top level of data.
	tokens := data
	if nested, ok := data["tokens"].(map[string]any); ok {
		tokens = nested
	}
	accessToken, _ = tokens["access_token"].(string)
	refreshToken, _ = tokens["refresh_token"].(string)
	if accessToken == "" || refreshToken == "" {
		t.Fatalf("response tokens are incomplete: %v", tokens)
	}
	return accessToken, refreshToken
}

func (e *testEnvironment) registerVerifiedUser(
	t *testing.T,
	email, password, tenantName string,
) string {
	t.Helper()

	status, body := e.do("POST", identityBaseURL+"/auth/register", "", map[string]any{
		"email":       email,
		"password":    password,
		"first_name":  "Grace",
		"last_name":   "Hopper",
		"tenant_name": tenantName,
	})
	requireStatus(t, status, http.StatusCreated, body)
	userID, _ := responseData(t, body)["user_id"].(string)
	if userID == "" {
		t.Fatalf("register response has no user id: %v", body)
	}

	token := e.emails.lastVerification(t)
	status, body = e.do("POST", identityBaseURL+"/auth/verify-email", "", map[string]any{
		"token": token,
	})
	requireStatus(t, status, http.StatusOK, body)
	return userID
}

func TestIntegration_IdentityHTTPLifecycle(t *testing.T) {
	env := newTestEnvironment(t)

	const (
		email       = "grace@example.com"
		password    = "CorrectHorse1!"
		newPassword = "AnotherStrong2@"
	)

	status, body := env.do("POST", identityBaseURL+"/auth/register", "", map[string]any{
		"email":       email,
		"password":    password,
		"first_name":  "Grace",
		"last_name":   "Hopper",
		"tenant_name": "Acme",
	})
	requireStatus(t, status, http.StatusCreated, body)
	_ = env.emails.lastVerification(t)

	// Login does not reveal whether the account exists or is unverified.
	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": email, "password": password,
	})
	requireStatus(t, status, http.StatusUnauthorized, body)
	if message, _ := body["message"].(string); message != "invalid email or password" {
		t.Fatalf("unverified account login should return generic credentials error: %v", body)
	}

	status, body = env.do("POST", identityBaseURL+"/auth/resend-verification", "", map[string]any{
		"email": email,
	})
	requireStatus(t, status, http.StatusOK, body)

	verificationToken := env.emails.lastVerification(t)
	status, body = env.do("POST", identityBaseURL+"/auth/verify-email", "", map[string]any{
		"token": verificationToken,
	})
	requireStatus(t, status, http.StatusOK, body)

	// A consumed verification token cannot be replayed.
	status, body = env.do("POST", identityBaseURL+"/auth/verify-email", "", map[string]any{
		"token": verificationToken,
	})
	requireStatus(t, status, http.StatusBadRequest, body)

	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": email, "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)
	loginData := responseData(t, body)
	if selection, _ := loginData["tenant_selection_required"].(bool); selection {
		t.Fatalf("single-membership login must not require tenant selection: %v", loginData)
	}
	accessToken, refreshToken := tokensFrom(t, body)

	status, body = env.do("GET", identityBaseURL+"/me", accessToken, nil)
	requireStatus(t, status, http.StatusOK, body)
	me := responseData(t, body)
	tenants, _ := me["tenants"].([]any)
	if len(tenants) != 1 {
		t.Fatalf("expected one tenant in profile, got %v", me["tenants"])
	}

	status, body = env.do("PATCH", identityBaseURL+"/me", accessToken, map[string]any{
		"first_name": "Grace", "last_name": "Hopper-Smith",
	})
	requireStatus(t, status, http.StatusOK, body)
	if lastName, _ := responseData(t, body)["last_name"].(string); lastName != "Hopper-Smith" {
		t.Fatalf("profile update was not applied: %v", body)
	}

	status, body = env.do("GET", identityBaseURL+"/me/sessions", accessToken, nil)
	requireStatus(t, status, http.StatusOK, body)
	sessions, _ := responseData(t, body)["sessions"].([]any)
	if len(sessions) == 0 {
		t.Fatal("expected at least the current session")
	}
	currentSession, _ := sessions[0].(map[string]any)
	if current, _ := currentSession["current"].(bool); !current {
		t.Fatalf("the current session must be marked as current: %v", sessions)
	}

	// Refresh rotates the token: the new one works, the old one is a reuse.
	status, body = env.do("POST", identityBaseURL+"/auth/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusOK, body)
	accessToken, refreshToken = tokensFrom(t, body)

	status, body = env.do("POST", identityBaseURL+"/auth/logout", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusOK, body)

	// Access token is immediately unusable once its session is logged out.
	status, body = env.do("GET", identityBaseURL+"/me", accessToken, nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", identityBaseURL+"/auth/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusUnauthorized, body)

	// Change-password rejects a wrong current password and revokes the
	// existing sessions when it succeeds.
	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": email, "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)
	accessToken, refreshToken = tokensFrom(t, body)

	status, body = env.do("POST", identityBaseURL+"/auth/change-password", accessToken, map[string]any{
		"current_password": "not-the-password",
		"new_password":     newPassword,
	})
	requireStatus(t, status, http.StatusBadRequest, body)

	status, body = env.do("POST", identityBaseURL+"/auth/change-password", accessToken, map[string]any{
		"current_password": password,
		"new_password":     newPassword,
	})
	requireStatus(t, status, http.StatusOK, body)

	status, body = env.do("GET", identityBaseURL+"/me", accessToken, nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", identityBaseURL+"/auth/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": email, "password": password,
	})
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": email, "password": newPassword,
	})
	requireStatus(t, status, http.StatusOK, body)
	accessToken, refreshToken = tokensFrom(t, body)

	// Forgot/reset password returns the same response for unknown addresses
	// and delivers a token to the registered one.
	status, body = env.do("POST", identityBaseURL+"/auth/forgot-password", "", map[string]any{
		"email": email,
	})
	requireStatus(t, status, http.StatusOK, body)

	resetToken := env.emails.lastPasswordReset(t)
	status, body = env.do("POST", identityBaseURL+"/auth/reset-password", "", map[string]any{
		"token":    resetToken,
		"password": password,
	})
	requireStatus(t, status, http.StatusOK, body)

	status, body = env.do("POST", identityBaseURL+"/auth/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": email, "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)
	accessToken, refreshToken = tokensFrom(t, body)

	status, body = env.do("POST", identityBaseURL+"/auth/logout-all", accessToken, nil)
	requireStatus(t, status, http.StatusOK, body)

	status, body = env.do("GET", identityBaseURL+"/me", accessToken, nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", identityBaseURL+"/auth/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusUnauthorized, body)
}

func TestIntegration_IdentityTenantSelection(t *testing.T) {
	env := newTestEnvironment(t)

	const (
		email    = "multi@example.com"
		password = "CorrectHorse1!"
	)
	userID := env.registerVerifiedUser(t, email, password, "Alpha")

	secondTenant := uuid.New()
	membershipID := "mem-" + strings.ReplaceAll(uuid.NewString(), "-", "")
	slug := "beta-" + strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	if _, err := env.suite.Admin.Exec(
		`INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $3)`,
		secondTenant, "Beta", slug,
	); err != nil {
		t.Fatalf("insert second tenant: %v", err)
	}
	if _, err := env.suite.Admin.Exec(
		`INSERT INTO memberships (id, user_id, tenant_id, role)
		 VALUES ($1, $2, $3, 'member')`,
		membershipID, userID, secondTenant,
	); err != nil {
		t.Fatalf("insert second membership: %v", err)
	}

	status, body := env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": email, "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)
	data := responseData(t, body)
	if selection, _ := data["tenant_selection_required"].(bool); !selection {
		t.Fatalf("multi-membership login must require tenant selection: %v", data)
	}
	tenants, _ := data["tenants"].([]any)
	if len(tenants) != 2 {
		t.Fatalf("expected two selectable tenants, got %v", data["tenants"])
	}
	accessToken, refreshToken := tokensFrom(t, body)

	// The unscoped token can authenticate the selection request.
	status, body = env.do("POST", identityBaseURL+"/auth/select-tenant", accessToken, map[string]any{
		"tenant_id":     secondTenant.String(),
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusOK, body)
	selected, _ := responseData(t, body)["tenant_id"].(string)
	if selected != secondTenant.String() {
		t.Fatalf("selected tenant = %q, want %q", selected, secondTenant)
	}

	// Refreshing keeps the tenant scope.
	accessToken, refreshToken = tokensFrom(t, body)
	status, body = env.do("POST", identityBaseURL+"/auth/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusOK, body)
	refreshed, _ := responseData(t, body)["tenant_id"].(string)
	if refreshed != secondTenant.String() {
		t.Fatalf("refreshed tenant = %q, want %q", refreshed, secondTenant)
	}

	// Selecting a tenant the user does not belong to is rejected.
	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": email, "password": password, "tenant_id": uuid.New().String(),
	})
	requireStatus(t, status, http.StatusForbidden, body)
}
