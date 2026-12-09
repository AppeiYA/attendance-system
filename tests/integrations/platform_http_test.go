//go:build integration

package integration_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	platformpostgres "github.com/AppeiYA/attendance-system/internal/platform/adapters/out/postgres"
	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/hasher"
)

const platformBaseURL = "/api/v1/platform/auth"

func seedPlatformUser(
	t *testing.T,
	env *testEnvironment,
	email, password string,
) string {
	t.Helper()

	hash, err := hasher.NewPasswordHasherWithCost(4).HashPassword(password)
	if err != nil {
		t.Fatalf("hash platform password: %v", err)
	}
	emailObject, err := shareddomain.NewEmail(email)
	if err != nil {
		t.Fatalf("build platform email: %v", err)
	}
	id := "pfu-" + strings.ReplaceAll(uuid.NewString(), "-", "")
	user, err := platformdomain.NewPlatformUser(id, emailObject, "Platform Admin", hash)
	if err != nil {
		t.Fatalf("build platform user: %v", err)
	}

	repository := platformpostgres.NewPlatformUserRepository(
		appdb.NewGlobalRepository(env.suite.App),
	)
	if err := repository.Save(context.Background(), user); err != nil {
		t.Fatalf("save platform user: %v", err)
	}
	return id
}

func TestIntegration_PlatformHTTPLifecycle(t *testing.T) {
	env := newTestEnvironment(t)

	const (
		platformEmail    = "operator@platform.test"
		platformPassword = "platform operator password"
	)
	platformUserID := seedPlatformUser(t, env, platformEmail, platformPassword)

	status, body := env.do("POST", platformBaseURL+"/login", "", map[string]any{
		"email": platformEmail, "password": "wrong-password",
	})
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", platformBaseURL+"/login", "", map[string]any{
		"email": platformEmail, "password": platformPassword,
	})
	requireStatus(t, status, http.StatusOK, body)
	loginData := responseData(t, body)
	userData, _ := loginData["user"].(map[string]any)
	if id, _ := userData["id"].(string); id != platformUserID {
		t.Fatalf("platform login returned user %v, want %s", userData["id"], platformUserID)
	}
	accessToken, refreshToken := tokensFrom(t, body)

	status, body = env.do("GET", platformBaseURL+"/me", accessToken, nil)
	requireStatus(t, status, http.StatusOK, body)
	meUser, _ := responseData(t, body)["user"].(map[string]any)
	if email, _ := meUser["email"].(string); email != platformEmail {
		t.Fatalf("platform profile email = %v, want %s", meUser["email"], platformEmail)
	}

	// A tenant user token must not authenticate against the platform surface.
	const userEmail = "tenant-user@example.com"
	const userPassword = "tenant user password"
	env.registerVerifiedUser(t, userEmail, userPassword, "Tenant")
	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": userEmail, "password": userPassword,
	})
	requireStatus(t, status, http.StatusOK, body)
	userAccessToken, _ := tokensFrom(t, body)

	status, body = env.do("GET", platformBaseURL+"/me", userAccessToken, nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	// The reverse must also hold: a platform token cannot reach the tenant
	// identity endpoints.
	status, body = env.do("GET", identityBaseURL+"/me", accessToken, nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", platformBaseURL+"/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusOK, body)
	accessToken, refreshToken = tokensFrom(t, body)

	status, body = env.do("POST", platformBaseURL+"/logout", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusOK, body)

	status, body = env.do("GET", platformBaseURL+"/me", accessToken, nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", platformBaseURL+"/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", platformBaseURL+"/login", "", map[string]any{
		"email": platformEmail, "password": platformPassword,
	})
	requireStatus(t, status, http.StatusOK, body)
	accessToken, refreshToken = tokensFrom(t, body)

	status, body = env.do("POST", platformBaseURL+"/logout-all", accessToken, nil)
	requireStatus(t, status, http.StatusOK, body)

	status, body = env.do("GET", platformBaseURL+"/me", accessToken, nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	status, body = env.do("POST", platformBaseURL+"/refresh", "", map[string]any{
		"refresh_token": refreshToken,
	})
	requireStatus(t, status, http.StatusUnauthorized, body)

	// Audit rows are written for both outcomes and never contain a secret.
	var succeeded, failed int
	if err := env.suite.Admin.Get(
		&succeeded,
		`SELECT count(*) FROM platform_audit_logs
		 WHERE event_type = 'platform.login.succeeded' AND actor_id = $1`,
		platformUserID,
	); err != nil {
		t.Fatalf("count successful platform logins: %v", err)
	}
	if err := env.suite.Admin.Get(
		&failed,
		`SELECT count(*) FROM platform_audit_logs
		 WHERE event_type = 'platform.login.failed'`,
	); err != nil {
		t.Fatalf("count failed platform logins: %v", err)
	}
	if succeeded < 2 {
		t.Fatalf("expected at least two successful platform logins, got %d", succeeded)
	}
	if failed < 1 {
		t.Fatalf("expected at least one failed platform login, got %d", failed)
	}

	var leaked int
	if err := env.suite.Admin.Get(
		&leaked,
		`SELECT count(*) FROM platform_audit_logs
		 WHERE metadata::text ILIKE '%' || $1 || '%'`,
		platformPassword,
	); err != nil {
		t.Fatalf("check audit rows for password leakage: %v", err)
	}
	if leaked != 0 {
		t.Fatalf("platform audit log contains the password in %d rows", leaked)
	}
}

func TestIntegration_PlatformIPAllowlist(t *testing.T) {
	env := newTestEnvironment(t, func(cfg *config.Config) {
		cfg.Platform.IPAllowlist = []string{"192.0.2.0/24"}
	})

	const (
		email    = "allowlisted@platform.test"
		password = "platform operator password"
	)
	seedPlatformUser(t, env, email, password)

	// The default test client address is inside the allowlist.
	status, body := env.do("POST", platformBaseURL+"/login", "", map[string]any{
		"email": email, "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)

	// Any other address is rejected before authentication runs.
	status, body = env.doWithRemote(
		"10.0.0.9:1234",
		"POST", platformBaseURL+"/login", "",
		map[string]any{"email": email, "password": password},
	)
	requireStatus(t, status, http.StatusForbidden, body)
}
