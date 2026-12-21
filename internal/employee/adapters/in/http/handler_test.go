package employeehttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/authcontext"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	handlerTestTenantID = "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b"
	handlerTestUserID   = "usr-admin"
	handlerTestMemberID = "mem-admin"
)

type handlerMembershipLookup struct {
	membership *identitydomain.Membership
	called     bool
	userID     string
	tenantID   uuid.UUID
}

func (m *handlerMembershipLookup) GetMembership(
	_ context.Context,
	userID string,
	tenantID uuid.UUID,
) (*identitydomain.Membership, error) {
	m.called = true
	m.userID = userID
	m.tenantID = tenantID
	return m.membership, nil
}

type inviteUseCaseStub struct {
	called bool
	req    employeein.InviteEmployeeRequest
}

func (s *inviteUseCaseStub) Execute(_ context.Context, req employeein.InviteEmployeeRequest) (*employeein.InviteEmployeeResponse, error) {
	s.called = true
	s.req = req
	return &employeein.InviteEmployeeResponse{InvitationID: "eiv-1", EmployeeID: "emp-1"}, nil
}

type acceptUseCaseStub struct {
	called bool
	req    employeein.AcceptInvitationRequest
}

func (s *acceptUseCaseStub) Execute(_ context.Context, req employeein.AcceptInvitationRequest) (*employeein.AcceptInvitationResponse, error) {
	s.called = true
	s.req = req
	return &employeein.AcceptInvitationResponse{EmployeeID: "emp-1", MembershipID: handlerTestMemberID}, nil
}

type resendUseCaseStub struct {
	called bool
	req    employeein.ResendInvitationRequest
}

func (s *resendUseCaseStub) Execute(_ context.Context, req employeein.ResendInvitationRequest) (*employeein.ResendInvitationResponse, error) {
	s.called = true
	s.req = req
	return &employeein.ResendInvitationResponse{InvitationID: req.InvitationID}, nil
}

type revokeUseCaseStub struct {
	called bool
	req    employeein.RevokeInvitationRequest
}

func (s *revokeUseCaseStub) Execute(_ context.Context, req employeein.RevokeInvitationRequest) error {
	s.called = true
	s.req = req
	return nil
}

func newTestRouter(portIn *employeein.InvitationPortIn, membership *identitydomain.Membership) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	authenticate := func(c *gin.Context) {
		authcontext.SetUser(c, handlerTestUserID, "user")
		ctx := tenantctx.WithTenant(c.Request.Context(), uuid.MustParse(handlerTestTenantID))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
	NewHandler(portIn, authenticate, &handlerMembershipLookup{membership: membership}).RegisterRoutes(router.Group("/api/v1"))
	return router
}

func newTestMembership(t *testing.T, role identitydomain.Role) *identitydomain.Membership {
	t.Helper()
	membership, err := identitydomain.NewMembership(
		handlerTestMemberID,
		handlerTestUserID,
		uuid.MustParse(handlerTestTenantID),
		role,
	)
	if err != nil {
		t.Fatalf("NewMembership: %v", err)
	}
	return membership
}

func serveJSON(router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestInviteHandlerForwardsRequest(t *testing.T) {
	inviteUC := &inviteUseCaseStub{}
	membership := newTestMembership(t, identitydomain.RoleAdmin)
	router := newTestRouter(&employeein.InvitationPortIn{InviteEmployee: inviteUC}, membership)
	startDate := "2030-01-02T03:04:05Z"
	rec := serveJSON(router, http.MethodPost, "/api/v1/employees/invitations", map[string]any{
		"email":                 "employee@example.com",
		"employee_code":         "EMP-001",
		"job_title":             "Engineer",
		"employment_type":       "FULL_TIME",
		"employment_start_date": startDate,
		"work_mode":             "REMOTE",
	})

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if !inviteUC.called {
		t.Fatal("InviteEmployee.Execute was not called")
	}
	if inviteUC.req.TenantID != handlerTestTenantID || inviteUC.req.InvitedByMembershipID != handlerTestMemberID ||
		inviteUC.req.InvitedEmail != "employee@example.com" || !inviteUC.req.EmploymentStartDate.Equal(time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatalf("InviteEmployee request = %+v", inviteUC.req)
	}
}

func TestInviteHandlerRejectsInvalidEmploymentStartDate(t *testing.T) {
	inviteUC := &inviteUseCaseStub{}
	router := newTestRouter(&employeein.InvitationPortIn{InviteEmployee: inviteUC}, newTestMembership(t, identitydomain.RoleAdmin))
	rec := serveJSON(router, http.MethodPost, "/api/v1/employees/invitations", map[string]any{
		"email":                 "employee@example.com",
		"employee_code":         "EMP-001",
		"job_title":             "Engineer",
		"employment_type":       "FULL_TIME",
		"employment_start_date": "not-a-date",
		"work_mode":             "REMOTE",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if inviteUC.called {
		t.Fatal("InviteEmployee.Execute should not be called for invalid employment_start_date")
	}
}

func TestAcceptHandlerForwardsRequest(t *testing.T) {
	acceptUC := &acceptUseCaseStub{}
	router := newTestRouter(&employeein.InvitationPortIn{AcceptInvitation: acceptUC}, nil)
	rec := serveJSON(router, http.MethodPost, "/api/v1/invitations/accept", map[string]string{
		"token":        "token-value",
		"first_name":   "Ada",
		"last_name":    "Lovelace",
		"phone_number": "+15551234567",
		"password":     "secret-password",
	})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !acceptUC.called || acceptUC.req.Token != "token-value" || acceptUC.req.FirstName != "Ada" ||
		acceptUC.req.LastName != "Lovelace" || acceptUC.req.PhoneNumber != "+15551234567" || acceptUC.req.Password != "secret-password" {
		t.Fatalf("AcceptInvitation request = %+v", acceptUC.req)
	}
}

func TestResendHandlerForwardsAuthenticatedMembership(t *testing.T) {
	resendUC := &resendUseCaseStub{}
	router := newTestRouter(&employeein.InvitationPortIn{ResendInvitation: resendUC}, newTestMembership(t, identitydomain.RoleAdmin))
	rec := serveJSON(router, http.MethodPost, "/api/v1/employees/invitations/eiv-1/resend", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !resendUC.called || resendUC.req.TenantID != handlerTestTenantID ||
		resendUC.req.InvitedByMembershipID != handlerTestMemberID || resendUC.req.InvitationID != "eiv-1" {
		t.Fatalf("ResendInvitation request = %+v", resendUC.req)
	}
}

func TestRevokeHandlerForwardsAuthenticatedMembership(t *testing.T) {
	revokeUC := &revokeUseCaseStub{}
	router := newTestRouter(&employeein.InvitationPortIn{RevokeInvitation: revokeUC}, newTestMembership(t, identitydomain.RoleAdmin))
	rec := serveJSON(router, http.MethodDelete, "/api/v1/employees/invitations/eiv-1", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !revokeUC.called || revokeUC.req.TenantID != handlerTestTenantID ||
		revokeUC.req.InvitedByMembershipID != handlerTestMemberID || revokeUC.req.InvitationID != "eiv-1" {
		t.Fatalf("RevokeInvitation request = %+v", revokeUC.req)
	}
}
