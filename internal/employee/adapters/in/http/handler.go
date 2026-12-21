package employeehttp

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/authcontext"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/response"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
)

type membershipLookup interface {
	GetMembership(ctx context.Context, userID string, tenantID uuid.UUID) (*identitydomain.Membership, error)
}

type Handler struct {
	portIn       *employeein.InvitationPortIn
	authenticate gin.HandlerFunc
	memberships  membershipLookup
}

func NewHandler(
	portIn *employeein.InvitationPortIn,
	authenticate gin.HandlerFunc,
	memberships membershipLookup,
) *Handler {
	return &Handler{
		portIn:       portIn,
		authenticate: authenticate,
		memberships:  memberships,
	}
}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	protected := router.Group("/employees")
	if h.authenticate != nil {
		protected.Use(h.authenticate)
	}
	protected.POST("/invitations", h.invite)
	protected.POST("/invitations/:invitationID/resend", h.resend)
	protected.DELETE("/invitations/:invitationID", h.revoke)

	router.POST("/invitations/accept", h.accept)
}

type inviteRequest struct {
	Email               string `json:"email" binding:"required,email"`
	EmployeeCode        string `json:"employee_code" binding:"required"`
	BranchID            string `json:"branch_id"`
	DepartmentID        string `json:"department_id"`
	ManagerID           string `json:"manager_id"`
	JobTitle            string `json:"job_title" binding:"required"`
	EmploymentType      string `json:"employment_type" binding:"required"`
	EmploymentStartDate string `json:"employment_start_date" binding:"required"`
	WorkMode            string `json:"work_mode" binding:"required"`
}

type acceptRequest struct {
	Token       string `json:"token" binding:"required"`
	FirstName   string `json:"first_name" binding:"required"`
	LastName    string `json:"last_name" binding:"required"`
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password" binding:"required"`
}

func (h *Handler) invite(c *gin.Context) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}
	tenantID, ok := tenantctx.FromContext(c.Request.Context())
	if !ok {
		response.Error(c, "tenant context is required", http.StatusForbidden, nil)
		return
	}
	membership, err := h.memberships.GetMembership(c.Request.Context(), userID, tenantID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if membership == nil {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}

	var body inviteRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, "invalid request body", http.StatusBadRequest, nil)
		return
	}
	startDate, err := time.Parse(time.RFC3339, body.EmploymentStartDate)
	if err != nil {
		response.Error(c, "employment_start_date must be RFC3339", http.StatusBadRequest, nil)
		return
	}
	result, err := h.portIn.InviteEmployee.Execute(c.Request.Context(), employeein.InviteEmployeeRequest{
		TenantID:              tenantID.String(),
		InvitedByMembershipID: membership.ID(),
		InvitedEmail:          body.Email,
		EmployeeCode:          body.EmployeeCode,
		BranchID:              body.BranchID,
		DepartmentID:          body.DepartmentID,
		ManagerID:             body.ManagerID,
		JobTitle:              body.JobTitle,
		EmploymentType:        body.EmploymentType,
		EmploymentStartDate:   startDate,
		WorkMode:              body.WorkMode,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "employee invitation created", http.StatusCreated, result)
}

func (h *Handler) resend(c *gin.Context) {
	tenantID, membershipID, ok := h.inviterContext(c)
	if !ok {
		return
	}
	result, err := h.portIn.ResendInvitation.Execute(c.Request.Context(), employeein.ResendInvitationRequest{
		TenantID:              tenantID.String(),
		InvitedByMembershipID: membershipID,
		InvitationID:          c.Param("invitationID"),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "employee invitation resent", http.StatusOK, result)
}

func (h *Handler) revoke(c *gin.Context) {
	tenantID, membershipID, ok := h.inviterContext(c)
	if !ok {
		return
	}
	if err := h.portIn.RevokeInvitation.Execute(c.Request.Context(), employeein.RevokeInvitationRequest{
		TenantID:              tenantID.String(),
		InvitedByMembershipID: membershipID,
		InvitationID:          c.Param("invitationID"),
	}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "employee invitation revoked", http.StatusOK, nil)
}

func (h *Handler) accept(c *gin.Context) {
	var body acceptRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, "invalid request body", http.StatusBadRequest, nil)
		return
	}
	result, err := h.portIn.AcceptInvitation.Execute(c.Request.Context(), employeein.AcceptInvitationRequest{
		Token:       body.Token,
		FirstName:   body.FirstName,
		LastName:    body.LastName,
		PhoneNumber: body.PhoneNumber,
		Password:    body.Password,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "employee invitation accepted", http.StatusOK, result)
}

func (h *Handler) inviterContext(c *gin.Context) (uuid.UUID, string, bool) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return uuid.Nil, "", false
	}
	tenantID, ok := tenantctx.FromContext(c.Request.Context())
	if !ok {
		response.Error(c, "tenant context is required", http.StatusForbidden, nil)
		return uuid.Nil, "", false
	}
	membership, err := h.memberships.GetMembership(c.Request.Context(), userID, tenantID)
	if err != nil {
		response.ErrorFrom(c, err)
		return uuid.Nil, "", false
	}
	if membership == nil || !membership.IsActive() || !membership.Role().CanManage() {
		response.Error(c, "membership is not allowed to manage invitations", http.StatusForbidden, nil)
		return uuid.Nil, "", false
	}
	return tenantID, membership.ID(), true
}
