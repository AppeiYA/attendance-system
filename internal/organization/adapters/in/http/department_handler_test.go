package organizationhttp

import (
	"reflect"
	"sort"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterDepartmentRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewDepartmentHandler(nil).RegisterRoutes(router.Group("/api/v1/departments"))

	got := make([]string, 0, len(router.Routes()))
	for _, route := range router.Routes() {
		got = append(got, route.Method+" "+route.Path)
	}
	sort.Strings(got)
	want := []string{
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
