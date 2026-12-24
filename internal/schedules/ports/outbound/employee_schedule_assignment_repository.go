package schedulesout

import (
	"context"
	"time"

	"github.com/AppeiYA/attendance-system/internal/schedules/domain"
)

// AssignmentFilter carries optional predicates for listing employee schedule
// assignments. A zero-value filter matches all assignments within the tenant.
type AssignmentFilter struct {
	// EmployeeID restricts results to assignments for this employee.
	// An empty string means no filter on employee.
	EmployeeID string

	// WorkScheduleID restricts results to assignments referencing this
	// schedule.
	WorkScheduleID string

	// ActiveAt, when non-zero, restricts results to assignments whose
	// effective period covers this point in time (effectiveFrom <= ActiveAt
	// and (effectiveUntil is null or effectiveUntil >= ActiveAt)).
	ActiveAt time.Time
}

// EmployeeScheduleAssignmentRepository persists and retrieves
// EmployeeScheduleAssignment aggregates.
type EmployeeScheduleAssignmentRepository interface {
	// Save persists a new assignment.
	// Implementations must enforce the no-overlap constraint within a
	// transaction and return ErrAssignmentOverlap when violated.
	Save(ctx context.Context, assignment *domain.EmployeeScheduleAssignment) error

	// FindByID returns the assignment with the given ID within tenantID, or
	// ErrEmployeeScheduleAssignmentNotFound when no row matches.
	FindByID(ctx context.Context, tenantID, assignmentID string) (*domain.EmployeeScheduleAssignment, error)

	// FindActiveForEmployee returns the single assignment that is active on
	// asOf for the given employee within tenantID. It returns
	// ErrEmployeeScheduleAssignmentNotFound when no assignment is active at
	// that point in time.
	FindActiveForEmployee(ctx context.Context, tenantID, employeeID string, asOf time.Time) (*domain.EmployeeScheduleAssignment, error)

	// FindOverlappingForEmployee returns all assignments for employeeID within
	// tenantID whose effective period overlaps [from, until]. A zero until
	// means open-ended. This is used by the application layer to enforce the
	// overlap invariant before saving a new assignment.
	FindOverlappingForEmployee(ctx context.Context, tenantID, employeeID string, from time.Time, until time.Time) ([]*domain.EmployeeScheduleAssignment, error)

	// Update persists mutations (e.g. closing an open-ended assignment) to an
	// existing assignment.
	Update(ctx context.Context, assignment *domain.EmployeeScheduleAssignment) error

	// ListByTenantID returns one page of assignments belonging to tenantID,
	// restricted by filter. The caller must pass a normalized limit and offset.
	// Use CountByTenantID to obtain the total for pagination.
	ListByTenantID(ctx context.Context, tenantID string, filter AssignmentFilter, limit, offset int) ([]*domain.EmployeeScheduleAssignment, error)

	// CountByTenantID returns the total number of assignments matching filter
	// within tenantID.
	CountByTenantID(ctx context.Context, tenantID string, filter AssignmentFilter) (int, error)
}
