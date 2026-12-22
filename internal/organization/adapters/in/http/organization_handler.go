package organizationhttp

import (
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	"github.com/gin-gonic/gin"
)

type OrganizationHandler struct {
	branches    *Handler
	departments *DepartmentHandler
}

func NewOrganizationHandler(portIn *organizationin.PortIn) *OrganizationHandler {
	return &OrganizationHandler{
		branches:    NewBranchHandler(portIn.Branches),
		departments: NewDepartmentHandler(portIn.Departments),
	}
}

// RegisterRoutes mounts branch and department routes under the supplied organization group.
func (h *OrganizationHandler) RegisterRoutes(router *gin.RouterGroup) {
	branches := router.Group("/branches")
	h.branches.RegisterRoutes(branches)

	departments := router.Group("/departments")
	h.departments.RegisterRoutes(departments)
}
