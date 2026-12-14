package organizationhttp

import (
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
