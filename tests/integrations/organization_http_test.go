//go:build integration

package integration_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func TestIntegration_OrganizationDomainLifecycleAndTenantIsolation(t *testing.T) {
	env := newTestEnvironment(t)
	const password = "CorrectHorse1!"

	status, body := env.do("GET", identityBaseURL+"/branches", "", nil)
	requireStatus(t, status, http.StatusUnauthorized, body)
	status, body = env.do("GET", identityBaseURL+"/departments", "", nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	userAID := env.registerVerifiedUser(t, "organization-a@example.com", password, "Organization A")
	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": "organization-a@example.com", "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)
	tokenA, _ := tokensFrom(t, body)

	userBID := env.registerVerifiedUser(t, "organization-b@example.com", password, "Organization B")
	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": "organization-b@example.com", "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)
	tokenB, _ := tokensFrom(t, body)
	var tenantAID, tenantBID uuid.UUID
	if err := env.suite.Admin.Get(&tenantAID, `SELECT tenant_id FROM memberships WHERE user_id = $1`, userAID); err != nil {
		t.Fatalf("load tenant A ID: %v", err)
	}
	if err := env.suite.Admin.Get(&tenantBID, `SELECT tenant_id FROM memberships WHERE user_id = $1`, userBID); err != nil {
		t.Fatalf("load tenant B ID: %v", err)
	}

	status, body = env.do("POST", identityBaseURL+"/branches", tokenA, map[string]any{
		"name": "Head Office", "city": "Lagos", "state": "Lagos", "country_code": "NG",
		"address_line1": "1 Marina Road", "address_line2": "Victoria Island",
		"latitude": 6.4550575, "longitude": 3.3845612, "geofence_radius": 100,
		"timezone": "Africa/Lagos", "tenant_id": tenantBID.String(),
	})
	requireStatus(t, status, http.StatusCreated, body)
	branchID, _ := responseData(t, body)["id"].(string)
	if branchID == "" {
		t.Fatalf("branch response has no ID: %v", body)
	}
	if mode, _ := responseData(t, body)["geofence_mode"].(string); mode != "STRICT" {
		t.Fatalf("default branch geofence_mode = %q, want STRICT", mode)
	}
	var branchTenantID uuid.UUID
	if err := env.suite.Admin.Get(&branchTenantID, `SELECT tenant_id FROM branches WHERE id = $1`, branchID); err != nil {
		t.Fatalf("load created branch tenant ID: %v", err)
	}
	if branchTenantID != tenantAID {
		t.Fatalf("branch was created for tenant %s, want authenticated tenant %s", branchTenantID, tenantAID)
	}
	var persistedMode string
	if err := env.suite.Admin.Get(&persistedMode, `SELECT geofence_mode FROM branches WHERE id = $1`, branchID); err != nil {
		t.Fatalf("load created branch geofence_mode: %v", err)
	}
	if persistedMode != "STRICT" {
		t.Fatalf("persisted geofence_mode = %q, want STRICT", persistedMode)
	}
	status, body = env.do("POST", identityBaseURL+"/branches", tokenA, map[string]any{
		"name": "head office", "city": "Lagos", "state": "Lagos", "country_code": "NG",
		"address_line1": "1 Marina Road", "latitude": 6.4550575, "longitude": 3.3845612,
		"geofence_radius": 100, "timezone": "Africa/Lagos",
	})
	requireStatus(t, status, http.StatusConflict, body)

	invalidBranches := []map[string]any{
		{"name": "Invalid Latitude", "latitude": 90.01, "longitude": 3.3845612, "geofence_radius": 100, "timezone": "Africa/Lagos"},
		{"name": "Invalid Longitude", "latitude": 6.4550575, "longitude": -180.01, "geofence_radius": 100, "timezone": "Africa/Lagos"},
		{"name": "Invalid Radius", "latitude": 6.4550575, "longitude": 3.3845612, "geofence_radius": 0, "timezone": "Africa/Lagos"},
		{"name": "Invalid Geofence Mode", "latitude": 6.4550575, "longitude": 3.3845612, "geofence_radius": 100, "geofence_mode": "INVALID", "timezone": "Africa/Lagos"},
		{"name": "Empty Geofence Mode", "latitude": 6.4550575, "longitude": 3.3845612, "geofence_radius": 100, "geofence_mode": "", "timezone": "Africa/Lagos"},
		{"name": "Invalid Timezone", "latitude": 6.4550575, "longitude": 3.3845612, "geofence_radius": 100, "timezone": "Mars/Olympus_Mons"},
	}
	for _, invalid := range invalidBranches {
		invalid["city"] = "Lagos"
		invalid["state"] = "Lagos"
		invalid["country_code"] = "NG"
		invalid["address_line1"] = "1 Marina Road"
		status, body = env.do("POST", identityBaseURL+"/branches", tokenA, invalid)
		requireStatus(t, status, http.StatusBadRequest, body)
	}

	status, body = env.do("GET", identityBaseURL+"/branches/"+branchID, tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	if name, _ := responseData(t, body)["name"].(string); name != "Head Office" {
		t.Fatalf("branch name = %q, want Head Office", name)
	}

	status, body = env.do("PUT", identityBaseURL+"/branches/"+branchID, tokenA, map[string]any{
		"name": "Lagos Headquarters", "city": "Lagos", "state": "Lagos", "country_code": "NG",
		"address_line1": "1 Marina Road", "address_line2": "Victoria Island",
		"latitude": 6.4550575, "longitude": 3.3845612, "geofence_radius": 125,
		"geofence_mode": "FLEXIBLE", "timezone": "Africa/Lagos", "is_active": true,
	})
	requireStatus(t, status, http.StatusOK, body)
	if name, _ := responseData(t, body)["name"].(string); name != "Lagos Headquarters" {
		t.Fatalf("updated branch name = %q", name)
	}
	if mode, _ := responseData(t, body)["geofence_mode"].(string); mode != "FLEXIBLE" {
		t.Fatalf("updated branch geofence_mode = %q, want FLEXIBLE", mode)
	}
	status, body = env.do("PUT", identityBaseURL+"/branches/"+branchID, tokenA, map[string]any{
		"name": "Lagos Headquarters", "city": "Lagos", "state": "Lagos", "country_code": "NG",
		"address_line1": "1 Marina Road", "address_line2": "Victoria Island",
		"latitude": 6.4550575, "longitude": 3.3845612, "geofence_radius": 125,
		"timezone": "Africa/Lagos", "is_active": true,
	})
	requireStatus(t, status, http.StatusOK, body)
	if mode, _ := responseData(t, body)["geofence_mode"].(string); mode != "FLEXIBLE" {
		t.Fatalf("geofence_mode changed when omitted on update: got %q, want FLEXIBLE", mode)
	}
	status, body = env.do("POST", identityBaseURL+"/branches/"+branchID+"/deactivate", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	if active, _ := responseData(t, body)["is_active"].(bool); active {
		t.Fatal("branch remained active after deactivation")
	}
	if mode, _ := responseData(t, body)["geofence_mode"].(string); mode != "FLEXIBLE" {
		t.Fatalf("geofence_mode after deactivate = %q, want FLEXIBLE", mode)
	}
	var branchActive bool
	if err := env.suite.Admin.Get(&branchActive, `SELECT is_active FROM branches WHERE id = $1`, branchID); err != nil {
		t.Fatalf("deactivated branch was deleted instead of retained: %v", err)
	}
	if branchActive {
		t.Fatal("retained branch is active after deactivation")
	}
	status, body = env.do("POST", identityBaseURL+"/branches/"+branchID+"/activate", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	if active, _ := responseData(t, body)["is_active"].(bool); !active {
		t.Fatal("branch is inactive after activation")
	}
	if mode, _ := responseData(t, body)["geofence_mode"].(string); mode != "FLEXIBLE" {
		t.Fatalf("geofence_mode after activate = %q, want FLEXIBLE", mode)
	}
	status, body = env.do("GET", identityBaseURL+"/branches?limit=1", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	branchPage := responseData(t, body)
	branchRows, _ := branchPage["branches"].([]any)
	if len(branchRows) != 1 || branchPage["total"] != float64(1) {
		t.Fatalf("unexpected tenant A branch page: %v", branchPage)
	}

	status, body = env.do("POST", identityBaseURL+"/departments", tokenA, map[string]any{
		"name": "Engineering", "tenant_id": tenantBID.String(),
	})
	requireStatus(t, status, http.StatusCreated, body)
	departmentID, _ := responseData(t, body)["id"].(string)
	if departmentID == "" {
		t.Fatalf("department response has no ID: %v", body)
	}
	var departmentTenantID uuid.UUID
	if err := env.suite.Admin.Get(&departmentTenantID, `SELECT tenant_id FROM departments WHERE id = $1`, departmentID); err != nil {
		t.Fatalf("load created department tenant ID: %v", err)
	}
	if departmentTenantID != tenantAID {
		t.Fatalf("department was created for tenant %s, want authenticated tenant %s", departmentTenantID, tenantAID)
	}
	status, body = env.do("POST", identityBaseURL+"/departments", tokenA, map[string]any{
		"name": "engineering",
	})
	requireStatus(t, status, http.StatusConflict, body)

	status, body = env.do("GET", identityBaseURL+"/departments/"+departmentID, tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	if name, _ := responseData(t, body)["name"].(string); name != "Engineering" {
		t.Fatalf("department name = %q, want Engineering", name)
	}
	status, body = env.do("PUT", identityBaseURL+"/departments/"+departmentID, tokenA, map[string]any{
		"name": "Product Engineering", "is_active": true,
	})
	requireStatus(t, status, http.StatusOK, body)
	if name, _ := responseData(t, body)["name"].(string); name != "Product Engineering" {
		t.Fatalf("updated department name = %q", name)
	}
	status, body = env.do("POST", identityBaseURL+"/departments/"+departmentID+"/deactivate", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	if active, _ := responseData(t, body)["is_active"].(bool); active {
		t.Fatal("department remained active after deactivation")
	}
	var departmentActive bool
	if err := env.suite.Admin.Get(&departmentActive, `SELECT is_active FROM departments WHERE id = $1`, departmentID); err != nil {
		t.Fatalf("deactivated department was deleted instead of retained: %v", err)
	}
	if departmentActive {
		t.Fatal("retained department is active after deactivation")
	}
	status, body = env.do("POST", identityBaseURL+"/departments/"+departmentID+"/activate", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	if active, _ := responseData(t, body)["is_active"].(bool); !active {
		t.Fatal("department is inactive after activation")
	}
	status, body = env.do("GET", identityBaseURL+"/departments?limit=1", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	departmentPage := responseData(t, body)
	departmentRows, _ := departmentPage["departments"].([]any)
	if len(departmentRows) != 1 || departmentPage["total"] != float64(1) {
		t.Fatalf("unexpected tenant A department page: %v", departmentPage)
	}

	status, body = env.do("GET", identityBaseURL+"/branches", tokenB, nil)
	requireStatus(t, status, http.StatusOK, body)
	if rows, _ := responseData(t, body)["branches"].([]any); len(rows) != 0 {
		t.Fatalf("tenant B can see tenant A branches: %v", rows)
	}
	status, body = env.do("GET", identityBaseURL+"/branches/"+branchID, tokenB, nil)
	requireStatus(t, status, http.StatusNotFound, body)
	status, body = env.do("GET", identityBaseURL+"/departments", tokenB, nil)
	requireStatus(t, status, http.StatusOK, body)
	if rows, _ := responseData(t, body)["departments"].([]any); len(rows) != 0 {
		t.Fatalf("tenant B can see tenant A departments: %v", rows)
	}
	status, body = env.do("GET", identityBaseURL+"/departments/"+departmentID, tokenB, nil)
	requireStatus(t, status, http.StatusNotFound, body)
	status, body = env.do("PUT", identityBaseURL+"/branches/"+branchID, tokenB, map[string]any{
		"name": "Stolen Branch", "city": "Lagos", "state": "Lagos", "country_code": "NG",
		"address_line1": "1 Marina Road", "latitude": 6.4550575, "longitude": 3.3845612,
		"geofence_radius": 100, "timezone": "Africa/Lagos", "is_active": true,
	})
	requireStatus(t, status, http.StatusNotFound, body)
	status, body = env.do("POST", identityBaseURL+"/branches/"+branchID+"/deactivate", tokenB, nil)
	requireStatus(t, status, http.StatusNotFound, body)
	status, body = env.do("PUT", identityBaseURL+"/departments/"+departmentID, tokenB, map[string]any{
		"name": "Stolen Department", "is_active": true,
	})
	requireStatus(t, status, http.StatusNotFound, body)
	status, body = env.do("POST", identityBaseURL+"/departments/"+departmentID+"/deactivate", tokenB, nil)
	requireStatus(t, status, http.StatusNotFound, body)

	status, body = env.do("POST", identityBaseURL+"/departments", tokenB, map[string]any{
		"name": "Product Engineering", "tenant_id": tenantAID.String(),
	})
	requireStatus(t, status, http.StatusCreated, body)
	status, body = env.do("POST", identityBaseURL+"/branches", tokenB, map[string]any{
		"name": "Lagos Headquarters", "city": "Lagos", "state": "Lagos", "country_code": "NG",
		"address_line1": "1 Marina Road", "latitude": 6.4550575, "longitude": 3.3845612,
		"geofence_radius": 100, "timezone": "Africa/Lagos", "tenant_id": tenantAID.String(),
	})
	requireStatus(t, status, http.StatusCreated, body)
	assertOrganizationRLSRejectsCrossTenantWrites(t, env, tenantAID, tenantBID)
}

func assertOrganizationRLSRejectsCrossTenantWrites(
	t *testing.T,
	env *testEnvironment,
	currentTenantID, rowTenantID uuid.UUID,
) {
	t.Helper()

	tenantContext := appdb.WithTenant(context.Background(), currentTenantID)
	txManager := appdb.NewTransactionManager(env.suite.App)
	repository := appdb.NewRepository(env.suite.App)
	branchID := "obr-" + uuid.NewString()
	err := txManager.WithinTransaction(tenantContext, func(ctx context.Context) error {
		executor, err := repository.Executor(ctx)
		if err != nil {
			return err
		}
		_, err = executor.ExecContext(ctx, `
			INSERT INTO branches (
				id, tenant_id, name, city, state, country_code, address_line1,
				latitude, longitude, geofence_radius, timezone
			) VALUES ($1, $2, 'cross-tenant-branch', 'Lagos', 'Lagos', 'NG', '1 Marina Road', 6.4, 3.3, 100, 'Africa/Lagos')
		`, branchID, rowTenantID)
		return err
	})
	if err == nil {
		t.Fatal("organization RLS allowed a branch insert for another tenant")
	}
	var postgresError *pq.Error
	if !errors.As(err, &postgresError) || postgresError.Code != "42501" {
		t.Fatalf("branch insert failed for a reason other than RLS: %v", err)
	}

	departmentID := "ode-" + uuid.NewString()
	err = txManager.WithinTransaction(tenantContext, func(ctx context.Context) error {
		executor, err := repository.Executor(ctx)
		if err != nil {
			return err
		}
		_, err = executor.ExecContext(ctx, `
			INSERT INTO departments (id, tenant_id, name)
			VALUES ($1, $2, 'cross-tenant-department')
		`, departmentID, rowTenantID)
		return err
	})
	if err == nil {
		t.Fatal("organization RLS allowed a department insert for another tenant")
	}
	postgresError = nil
	if !errors.As(err, &postgresError) || postgresError.Code != "42501" {
		t.Fatalf("department insert failed for a reason other than RLS: %v", err)
	}

	var branchCount, departmentCount int
	if err := env.suite.Admin.Get(&branchCount, `SELECT count(*) FROM branches WHERE id = $1`, branchID); err != nil {
		t.Fatalf("check cross-tenant branch insert: %v", err)
	}
	if err := env.suite.Admin.Get(&departmentCount, `SELECT count(*) FROM departments WHERE id = $1`, departmentID); err != nil {
		t.Fatalf("check cross-tenant department insert: %v", err)
	}
	if branchCount != 0 || departmentCount != 0 {
		t.Fatalf("cross-tenant rows persisted: branches=%d departments=%d", branchCount, departmentCount)
	}

	global := appdb.NewGlobalRepository(env.suite.App)
	var tenantSetting *string
	if err := global.Executor().QueryRowxContext(
		context.Background(),
		`SELECT current_setting('app.current_tenant', true)`,
	).Scan(&tenantSetting); err != nil {
		t.Fatalf("read pooled tenant setting after RLS rollback: %v", err)
	}
	if tenantSetting != nil && *tenantSetting != "" {
		t.Fatalf("tenant setting leaked into pooled connection after RLS rollback: %q", *tenantSetting)
	}
}
