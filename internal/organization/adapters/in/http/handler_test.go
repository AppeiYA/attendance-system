package organizationhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"testing"

	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	"github.com/gin-gonic/gin"
)

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewBranchHandler(nil).RegisterRoutes(router.Group("/api/v1/branches"))

	got := make([]string, 0, len(router.Routes()))
	for _, route := range router.Routes() {
		got = append(got, route.Method+" "+route.Path)
	}
	sort.Strings(got)
	want := []string{
		"GET /api/v1/branches",
		"GET /api/v1/branches/:branchID",
		"POST /api/v1/branches",
		"POST /api/v1/branches/:branchID/activate",
		"POST /api/v1/branches/:branchID/deactivate",
		"PUT /api/v1/branches/:branchID",
	}
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("registered routes = %v, want %v", got, want)
	}
}

func TestOrganizationHandlerRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewOrganizationHandler(&organizationin.PortIn{}).RegisterRoutes(router.Group("/api/v1"))

	got := make([]string, 0, len(router.Routes()))
	for _, route := range router.Routes() {
		got = append(got, route.Method+" "+route.Path)
	}
	sort.Strings(got)
	want := []string{
		"GET /api/v1/branches",
		"GET /api/v1/branches/:branchID",
		"POST /api/v1/branches",
		"POST /api/v1/branches/:branchID/activate",
		"POST /api/v1/branches/:branchID/deactivate",
		"PUT /api/v1/branches/:branchID",
		"GET /api/v1/departments",
		"GET /api/v1/departments/:departmentID",
		"POST /api/v1/departments",
		"POST /api/v1/departments/:departmentID/activate",
		"POST /api/v1/departments/:departmentID/deactivate",
		"PUT /api/v1/departments/:departmentID",
	}
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("registered routes = %v, want %v", got, want)
	}
}

type stubCreateBranchUseCase struct {
	called bool
	req    organizationin.CreateBranchRequest
}

func (s *stubCreateBranchUseCase) Execute(
	_ context.Context,
	req organizationin.CreateBranchRequest,
) (*organizationin.BranchResponse, error) {
	s.called = true
	s.req = req
	mode := req.GeofenceMode
	if mode == "" {
		mode = "STRICT"
	}
	return &organizationin.BranchResponse{ID: "obr-1", GeofenceMode: mode}, nil
}

type stubUpdateBranchUseCase struct {
	called bool
	req    organizationin.UpdateBranchRequest
}

func (s *stubUpdateBranchUseCase) Execute(
	_ context.Context,
	_ string,
	req organizationin.UpdateBranchRequest,
) (*organizationin.BranchResponse, error) {
	s.called = true
	s.req = req
	mode := req.GeofenceMode
	if mode == "" {
		mode = "STRICT"
	}
	return &organizationin.BranchResponse{ID: "obr-1", GeofenceMode: mode, IsActive: req.IsActive}, nil
}

func TestBranchHandlerGeofenceModeForwarding(t *testing.T) {
	gin.SetMode(gin.TestMode)

	basePayload := func() map[string]any {
		return map[string]any{
			"name":            "Head Office",
			"city":            "Lagos",
			"state":           "Lagos",
			"country_code":    "NG",
			"address_line1":   "1 Marina Road",
			"latitude":        6.4550575,
			"longitude":       3.3845612,
			"geofence_radius": 100,
			"timezone":        "Africa/Lagos",
		}
	}

	t.Run("create omitted geofence_mode forwards empty string", func(t *testing.T) {
		createUC := &stubCreateBranchUseCase{}
		router := gin.New()
		NewBranchHandler(&organizationin.BranchPortIn{CreateBranch: createUC}).RegisterRoutes(router.Group("/branches"))

		body, _ := json.Marshal(basePayload())
		req := httptest.NewRequest(http.MethodPost, "/branches", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		if !createUC.called || createUC.req.GeofenceMode != "" {
			t.Fatalf("called=%v geofence_mode=%q, want called=true empty", createUC.called, createUC.req.GeofenceMode)
		}
	})

	t.Run("create explicit flexible geofence_mode forwards value", func(t *testing.T) {
		createUC := &stubCreateBranchUseCase{}
		router := gin.New()
		NewBranchHandler(&organizationin.BranchPortIn{CreateBranch: createUC}).RegisterRoutes(router.Group("/branches"))

		payload := basePayload()
		payload["geofence_mode"] = "FLEXIBLE"
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/branches", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		if createUC.req.GeofenceMode != "FLEXIBLE" {
			t.Fatalf("geofence_mode = %q, want FLEXIBLE", createUC.req.GeofenceMode)
		}
	})

	t.Run("create empty string geofence_mode returns validation error", func(t *testing.T) {
		createUC := &stubCreateBranchUseCase{}
		router := gin.New()
		NewBranchHandler(&organizationin.BranchPortIn{CreateBranch: createUC}).RegisterRoutes(router.Group("/branches"))

		payload := basePayload()
		payload["geofence_mode"] = ""
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/branches", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
		if createUC.called {
			t.Fatal("usecase should not be called for empty string geofence_mode")
		}
	})

	t.Run("update explicit flexible geofence_mode forwards value", func(t *testing.T) {
		updateUC := &stubUpdateBranchUseCase{}
		router := gin.New()
		NewBranchHandler(&organizationin.BranchPortIn{UpdateBranch: updateUC}).RegisterRoutes(router.Group("/branches"))

		payload := basePayload()
		payload["is_active"] = true
		payload["geofence_mode"] = "FLEXIBLE"
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPut, "/branches/obr-1", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if !updateUC.called || updateUC.req.GeofenceMode != "FLEXIBLE" {
			t.Fatalf("called=%v geofence_mode=%q, want called=true FLEXIBLE", updateUC.called, updateUC.req.GeofenceMode)
		}
	})

	t.Run("update empty string geofence_mode returns validation error", func(t *testing.T) {
		updateUC := &stubUpdateBranchUseCase{}
		router := gin.New()
		NewBranchHandler(&organizationin.BranchPortIn{UpdateBranch: updateUC}).RegisterRoutes(router.Group("/branches"))

		payload := basePayload()
		payload["is_active"] = true
		payload["geofence_mode"] = ""
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPut, "/branches/obr-1", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
		if updateUC.called {
			t.Fatal("usecase should not be called for empty string geofence_mode")
		}
	})
}
