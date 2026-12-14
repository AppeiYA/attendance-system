//go:build integration

package integration_test

import (
	"net/http"
	"testing"
)

func TestIntegration_OrganizationDomainLifecycleAndTenantIsolation(t *testing.T) {
	env := newTestEnvironment(t)
	const password = "CorrectHorse1!"

	status, body := env.do("GET", identityBaseURL+"/branches", "", nil)
	requireStatus(t, status, http.StatusUnauthorized, body)
	status, body = env.do("GET", identityBaseURL+"/departments", "", nil)
	requireStatus(t, status, http.StatusUnauthorized, body)

	env.registerVerifiedUser(t, "organization-a@example.com", password, "Organization A")
	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": "organization-a@example.com", "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)
	tokenA, _ := tokensFrom(t, body)

	env.registerVerifiedUser(t, "organization-b@example.com", password, "Organization B")
	status, body = env.do("POST", identityBaseURL+"/auth/login", "", map[string]any{
		"email": "organization-b@example.com", "password": password,
	})
	requireStatus(t, status, http.StatusOK, body)
	tokenB, _ := tokensFrom(t, body)

	status, body = env.do("POST", identityBaseURL+"/branches", tokenA, map[string]any{
		"name": "Head Office", "city": "Lagos", "state": "Lagos", "country_code": "NG",
		"address_line1": "1 Marina Road", "address_line2": "Victoria Island",
		"latitude": 6.4550575, "longitude": 3.3845612, "geofence_radius": 100,
		"timezone": "Africa/Lagos",
	})
	requireStatus(t, status, http.StatusCreated, body)
	branchID, _ := responseData(t, body)["id"].(string)
	if branchID == "" {
		t.Fatalf("branch response has no ID: %v", body)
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
		"timezone": "Africa/Lagos", "is_active": true,
	})
	requireStatus(t, status, http.StatusOK, body)
	if name, _ := responseData(t, body)["name"].(string); name != "Lagos Headquarters" {
		t.Fatalf("updated branch name = %q", name)
	}
	status, body = env.do("POST", identityBaseURL+"/branches/"+branchID+"/deactivate", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	if active, _ := responseData(t, body)["is_active"].(bool); active {
		t.Fatal("branch remained active after deactivation")
	}
	status, body = env.do("POST", identityBaseURL+"/branches/"+branchID+"/activate", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	if active, _ := responseData(t, body)["is_active"].(bool); !active {
		t.Fatal("branch is inactive after activation")
	}
	status, body = env.do("GET", identityBaseURL+"/branches?limit=1", tokenA, nil)
	requireStatus(t, status, http.StatusOK, body)
	branchPage := responseData(t, body)
	branchRows, _ := branchPage["branches"].([]any)
	if len(branchRows) != 1 || branchPage["total"] != float64(1) {
		t.Fatalf("unexpected tenant A branch page: %v", branchPage)
	}

	status, body = env.do("POST", identityBaseURL+"/departments", tokenA, map[string]any{
		"name": "Engineering",
	})
	requireStatus(t, status, http.StatusCreated, body)
	departmentID, _ := responseData(t, body)["id"].(string)
	if departmentID == "" {
		t.Fatalf("department response has no ID: %v", body)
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

	status, body = env.do("POST", identityBaseURL+"/departments", tokenB, map[string]any{
		"name": "Product Engineering",
	})
	requireStatus(t, status, http.StatusCreated, body)
	status, body = env.do("POST", identityBaseURL+"/branches", tokenB, map[string]any{
		"name": "Lagos Headquarters", "city": "Lagos", "state": "Lagos", "country_code": "NG",
		"address_line1": "1 Marina Road", "latitude": 6.4550575, "longitude": 3.3845612,
		"geofence_radius": 100, "timezone": "Africa/Lagos",
	})
	requireStatus(t, status, http.StatusCreated, body)
}
