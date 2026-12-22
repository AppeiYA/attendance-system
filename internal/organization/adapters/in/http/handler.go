package organizationhttp

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/response"
)

type Handler struct {
	portIn *organizationin.BranchPortIn
}

func NewBranchHandler(portIn *organizationin.BranchPortIn) *Handler {
	return &Handler{portIn: portIn}
}

// RegisterRoutes mounts tenant-scoped branch endpoints on the supplied group.
// Callers must apply tenant-user authentication to the group first.
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("", h.createBranch)
	router.GET("", h.listBranches)
	router.GET("/:branchID", h.getBranch)
	router.PUT("/:branchID", h.updateBranch)
	router.POST("/:branchID/activate", h.activateBranch)
	router.POST("/:branchID/deactivate", h.deactivateBranch)
}

type branchRequest struct {
	Name           string  `json:"name" binding:"required"`
	City           string  `json:"city" binding:"required"`
	State          string  `json:"state" binding:"required"`
	CountryCode    string  `json:"country_code" binding:"required,len=2"`
	AddressLine1   string  `json:"address_line1" binding:"required"`
	AddressLine2   string  `json:"address_line2,omitempty"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	GeofenceRadius int     `json:"geofence_radius" binding:"required,gt=0"`
	GeofenceMode   *string `json:"geofence_mode,omitempty"`
	Timezone       string  `json:"timezone" binding:"required"`
	IsActive       *bool   `json:"is_active,omitempty"`
}

func (h *Handler) createBranch(c *gin.Context) {
	var body branchRequest
	if !bindOrganizationJSON(c, &body) {
		return
	}
	geofenceMode, ok := extractGeofenceMode(c, body.GeofenceMode)
	if !ok {
		return
	}
	result, err := h.portIn.CreateBranch.Execute(c.Request.Context(), organizationin.CreateBranchRequest{
		Name:           body.Name,
		City:           body.City,
		State:          body.State,
		CountryCode:    body.CountryCode,
		AddressLine1:   body.AddressLine1,
		AddressLine2:   body.AddressLine2,
		Latitude:       body.Latitude,
		Longitude:      body.Longitude,
		GeofenceRadius: body.GeofenceRadius,
		GeofenceMode:   geofenceMode,
		Timezone:       body.Timezone,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "branch created", http.StatusCreated, result)
}

func (h *Handler) getBranch(c *gin.Context) {
	result, err := h.portIn.GetBranch.Execute(c.Request.Context(), c.Param("branchID"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "branch retrieved", http.StatusOK, result)
}

func (h *Handler) listBranches(c *gin.Context) {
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
	result, err := h.portIn.ListBranches.Execute(c.Request.Context(), organizationin.ListBranchesRequest{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "branches retrieved", http.StatusOK, result)
}

func (h *Handler) updateBranch(c *gin.Context) {
	var body branchRequest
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
	geofenceMode, ok := extractGeofenceMode(c, body.GeofenceMode)
	if !ok {
		return
	}
	result, err := h.portIn.UpdateBranch.Execute(c.Request.Context(), c.Param("branchID"), organizationin.UpdateBranchRequest{
		Name:           body.Name,
		City:           body.City,
		State:          body.State,
		CountryCode:    body.CountryCode,
		AddressLine1:   body.AddressLine1,
		AddressLine2:   body.AddressLine2,
		Latitude:       body.Latitude,
		Longitude:      body.Longitude,
		GeofenceRadius: body.GeofenceRadius,
		GeofenceMode:   geofenceMode,
		Timezone:       body.Timezone,
		IsActive:       *body.IsActive,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "branch updated", http.StatusOK, result)
}

func (h *Handler) activateBranch(c *gin.Context) {
	result, err := h.portIn.ActivateBranch.Execute(c.Request.Context(), c.Param("branchID"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "branch activated", http.StatusOK, result)
}

func (h *Handler) deactivateBranch(c *gin.Context) {
	result, err := h.portIn.DeactivateBranch.Execute(c.Request.Context(), c.Param("branchID"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "branch deactivated", http.StatusOK, result)
}

func extractGeofenceMode(c *gin.Context, raw *string) (string, bool) {
	if raw == nil {
		return "", true
	}
	if *raw == "" {
		response.ErrorWithDetails(
			c,
			"validation_error",
			"invalid request body",
			http.StatusBadRequest,
			[]response.FieldError{{Field: "geofence_mode", Message: "must be one of [STRICT FLEXIBLE]"}},
		)
		return "", false
	}
	return *raw, true
}

func bindOrganizationJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		response.ErrorWithDetails(
			c,
			"validation_error",
			"invalid request body",
			http.StatusBadRequest,
			response.ValidationErrors(err),
		)
		return false
	}
	return true
}

func queryInt(c *gin.Context, key string) (int, error) {
	value := c.Query(key)
	if value == "" {
		return 0, nil
	}
	return strconv.Atoi(value)
}

func queryParameterError(c *gin.Context, field string) {
	response.ErrorWithDetails(
		c,
		"validation_error",
		"invalid query parameter",
		http.StatusBadRequest,
		[]response.FieldError{{Field: field, Message: "must be an integer"}},
	)
}
