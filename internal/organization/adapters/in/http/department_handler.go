package organizationhttp

import (
	"net/http"

	"github.com/gin-gonic/gin"

	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/response"
)

type DepartmentHandler struct {
	portIn *organizationin.DepartmentPortIn
}

func NewDepartmentHandler(portIn *organizationin.DepartmentPortIn) *DepartmentHandler {
	return &DepartmentHandler{portIn: portIn}
}

// RegisterRoutes mounts tenant-scoped department endpoints on the supplied
// group. Callers must apply tenant-user authentication to the group first.
func (h *DepartmentHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("", h.createDepartment)
	router.GET("", h.listDepartments)
	router.GET("/:departmentID", h.getDepartment)
	router.PUT("/:departmentID", h.updateDepartment)
	router.POST("/:departmentID/activate", h.activateDepartment)
	router.POST("/:departmentID/deactivate", h.deactivateDepartment)
}

type departmentRequest struct {
	Name     string `json:"name" binding:"required"`
	IsActive *bool  `json:"is_active,omitempty"`
}

func (h *DepartmentHandler) createDepartment(c *gin.Context) {
	var body departmentRequest
	if !bindOrganizationJSON(c, &body) {
		return
	}
	result, err := h.portIn.CreateDepartment.Execute(c.Request.Context(), organizationin.CreateDepartmentRequest{
		Name: body.Name,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "department created", http.StatusCreated, result)
}

func (h *DepartmentHandler) getDepartment(c *gin.Context) {
	result, err := h.portIn.GetDepartment.Execute(c.Request.Context(), c.Param("departmentID"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "department retrieved", http.StatusOK, result)
}

func (h *DepartmentHandler) listDepartments(c *gin.Context) {
	limit, err := queryInt(c, "limit")
	if err != nil {
		queryParameterError(c, "limit")
		return
	}
	offset, err := queryInt(c, "offset")
	if err != nil {
		queryParameterError(c, "offset")
		return
	}
	result, err := h.portIn.ListDepartments.Execute(
		c.Request.Context(),
		organizationin.ListDepartmentsRequest{Limit: limit, Offset: offset},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "departments retrieved", http.StatusOK, result)
}

func (h *DepartmentHandler) updateDepartment(c *gin.Context) {
	var body departmentRequest
	if !bindOrganizationJSON(c, &body) {
		return
	}
	if body.IsActive == nil {
		response.ErrorWithDetails(
			c,
			"validation_error",
			"invalid request body",
			http.StatusBadRequest,
			[]response.FieldError{{Field: "is_active", Message: "this field is required"}},
		)
		return
	}
	result, err := h.portIn.UpdateDepartment.Execute(
		c.Request.Context(),
		c.Param("departmentID"),
		organizationin.UpdateDepartmentRequest{Name: body.Name, IsActive: *body.IsActive},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "department updated", http.StatusOK, result)
}

func (h *DepartmentHandler) activateDepartment(c *gin.Context) {
	result, err := h.portIn.ActivateDepartment.Execute(c.Request.Context(), c.Param("departmentID"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "department activated", http.StatusOK, result)
}

func (h *DepartmentHandler) deactivateDepartment(c *gin.Context) {
	result, err := h.portIn.DeactivateDepartment.Execute(c.Request.Context(), c.Param("departmentID"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "department deactivated", http.StatusOK, result)
}
