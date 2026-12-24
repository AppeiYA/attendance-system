package schedulesin

import (
	"context"
	"time"
)

// ─────────────────────────────────────────────────────────────
// Shared response type
// ─────────────────────────────────────────────────────────────

// AssignmentResponse is the read model returned by assignment use cases.
type AssignmentResponse struct {
	ID             string
	TenantID       string
	EmployeeID     string
	WorkScheduleID string
	EffectiveFrom  time.Time
	// EffectiveUntil is nil when the assignment is open-ended.
	EffectiveUntil *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ─────────────────────────────────────────────────────────────
// AssignSchedule
// ─────────────────────────────────────────────────────────────

// AssignScheduleRequest assigns a work schedule to an employee for a defined
// (possibly open-ended) period. TenantID is injected from the authenticated
// session.
type AssignScheduleRequest struct {
	// TenantID is set by the HTTP handler from the authenticated session.
	TenantID       string
	EmployeeID     string
	WorkScheduleID string
	EffectiveFrom  time.Time
	// EffectiveUntil is optional; a zero value means open-ended.
	EffectiveUntil time.Time
}

// AssignScheduleUseCase assigns a work schedule to an employee. It verifies
// that both the employee and the schedule belong to the same tenant, and
// rejects the assignment when it would overlap an existing one.
type AssignScheduleUseCase interface {
	Execute(ctx context.Context, req AssignScheduleRequest) (*AssignmentResponse, error)
}

// ─────────────────────────────────────────────────────────────
// UpdateScheduleAssignment
// ─────────────────────────────────────────────────────────────

// UpdateScheduleAssignmentRequest updates the effective period of an existing
// assignment. TenantID is injected from the authenticated session.
//
// Updating an assignment means changing its effectiveFrom or effectiveUntil.
// Changing which schedule or employee the assignment refers to is not
// supported; create a new assignment and close the old one instead.
type UpdateScheduleAssignmentRequest struct {
	// TenantID is set by the HTTP handler from the authenticated session.
	TenantID     string
	AssignmentID string
	EffectiveFrom  time.Time
	// EffectiveUntil is optional; a zero value means open-ended.
	EffectiveUntil time.Time
}

// UpdateScheduleAssignmentUseCase adjusts the effective period of an existing
// assignment. It rejects updates that would create overlaps with other
// assignments for the same employee.
type UpdateScheduleAssignmentUseCase interface {
	Execute(ctx context.Context, req UpdateScheduleAssignmentRequest) (*AssignmentResponse, error)
}

// ─────────────────────────────────────────────────────────────
// GetEmployeeActiveAssignment
// ─────────────────────────────────────────────────────────────

// GetEmployeeActiveAssignmentUseCase returns the assignment that is active for
// the given employee at a specified point in time (defaulting to now when
// asOf is zero). The tenant is resolved from the context.
type GetEmployeeActiveAssignmentUseCase interface {
	Execute(ctx context.Context, employeeID string, asOf time.Time) (*AssignmentResponse, error)
}

// ─────────────────────────────────────────────────────────────
// ListEmployeeAssignments
// ─────────────────────────────────────────────────────────────

const (
	ListAssignmentsDefaultLimit = 50
	ListAssignmentsMaxLimit     = 100
)

// ListEmployeeAssignmentsRequest lists the full assignment history for one
// employee. TenantID is injected from the authenticated session context.
type ListEmployeeAssignmentsRequest struct {
	EmployeeID string
	Limit      int
	Offset     int
}

// Page returns normalized pagination values for repository calls.
func (r ListEmployeeAssignmentsRequest) Page() (limit, offset int) {
	limit = r.Limit
	if limit <= 0 {
		limit = ListAssignmentsDefaultLimit
	}
	if limit > ListAssignmentsMaxLimit {
		limit = ListAssignmentsMaxLimit
	}
	offset = r.Offset
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// ListEmployeeAssignmentsResponse returns the full assignment history for one
// employee, ordered from most recent to oldest.
type ListEmployeeAssignmentsResponse struct {
	Assignments []AssignmentResponse
	Total       int
}

// ListEmployeeAssignmentsUseCase returns all assignments for a given employee
// within the tenant, including historical ones. The tenant is resolved from
// the context.
type ListEmployeeAssignmentsUseCase interface {
	Execute(ctx context.Context, req ListEmployeeAssignmentsRequest) (*ListEmployeeAssignmentsResponse, error)
}
