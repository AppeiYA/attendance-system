package employeein

import (
	"context"
	"time"
)

// ─────────────────────────────────────────────────────────────
// Request and response
// ─────────────────────────────────────────────────────────────

// InviteEmployeeRequest carries the employee details supplied by an
// authenticated tenant administrator. The administrator's identity and tenant
// context must be injected by the caller from trusted application context
// (e.g. JWT claims), never from the request body.
type InviteEmployeeRequest struct {
	// TenantID is the tenant the employee will belong to.
	// Set by the HTTP handler from the authenticated session, not from body input.
	TenantID string

	// InvitedByMembershipID is the membership ID of the administrator issuing
	// the invitation.
	// Set by the HTTP handler from the authenticated session.
	InvitedByMembershipID string

	// InvitedEmail is the email address the invitation will be delivered to.
	InvitedEmail string

	// EmployeeCode is the administrator-assigned identifier for this employee
	// within the tenant.
	EmployeeCode string

	// BranchID is the optional branch the employee will be assigned to.
	// An empty string means no branch is assigned at invitation time.
	BranchID string

	// DepartmentID is the optional department the employee will be assigned to.
	// An empty string means no department is assigned at invitation time.
	DepartmentID string

	// ManagerID is the optional employee ID of this employee's direct manager.
	// An empty string means no manager is assigned at invitation time.
	ManagerID string

	// JobTitle is the employee's role within the organisation.
	JobTitle string

	// EmploymentType describes the contractual nature of the employment
	// (e.g. FULL_TIME, PART_TIME, CONTRACT).
	EmploymentType string

	// WorkMode describes where the employee performs their work
	// (e.g. ONSITE, REMOTE, HYBRID).
	WorkMode string

	// EmploymentStartDate is the date on which the employment begins.
	EmploymentStartDate time.Time
}

// InviteEmployeeResponse is returned when an invitation is successfully
// created and queued for delivery.
type InviteEmployeeResponse struct {
	InvitationID string
	InvitedEmail string
	EmployeeID   string
	ExpiresAt    time.Time
}

// ─────────────────────────────────────────────────────────────
// Use case interface
// ─────────────────────────────────────────────────────────────

// InviteEmployeeUseCase initiates the employee onboarding workflow. It creates
// an employee record in the INVITED state, persists a hashed invitation token,
// and dispatches the invitation email.
type InviteEmployeeUseCase interface {
	Execute(ctx context.Context, req InviteEmployeeRequest) (*InviteEmployeeResponse, error)
}
