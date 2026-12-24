package schedulesout

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	// ErrTenantContextRequired is returned when a repository or use case
	// requires a tenant in the context but none is present.
	ErrTenantContextRequired = customerrors.NewForbiddenError("tenant context is required")

	// ErrTenantMismatch is returned when the tenant in the context differs
	// from the tenant supplied by the caller.
	ErrTenantMismatch = customerrors.NewForbiddenError("tenant context does not match the requested tenant")

	// ErrWorkScheduleNotFound is returned when no work schedule matching the
	// given ID exists within the tenant.
	ErrWorkScheduleNotFound = customerrors.NewNotFoundError("work schedule not found")

	// ErrScheduleDayNotFound is returned when a schedule day cannot be located.
	ErrScheduleDayNotFound = customerrors.NewNotFoundError("schedule day not found")

	// ErrScheduleNameConflict is returned when a schedule with the same name
	// already exists within the tenant.
	ErrScheduleNameConflict = customerrors.NewConflictError("a work schedule with this name already exists")

	// ErrEmployeeScheduleAssignmentNotFound is returned when no assignment
	// matching the given ID exists within the tenant.
	ErrEmployeeScheduleAssignmentNotFound = customerrors.NewNotFoundError("employee schedule assignment not found")

	// ErrAssignmentOverlap is returned when saving an assignment whose
	// effective period overlaps an existing active assignment for the same
	// employee.
	ErrAssignmentOverlap = customerrors.NewConflictError("employee already has an active schedule assignment that overlaps this period")

	// ErrShiftInstanceNotFound is returned when no shift instance matching
	// the given ID exists within the tenant.
	ErrShiftInstanceNotFound = customerrors.NewNotFoundError("shift instance not found")

	// ErrEmployeeNotFound is returned when a cross-domain lookup for an
	// employee yields no match within the tenant.
	ErrEmployeeNotFound = customerrors.NewNotFoundError("employee not found")

	// ErrBranchNotFound is returned when a cross-domain lookup for a branch
	// yields no match within the tenant.
	ErrBranchNotFound = customerrors.NewNotFoundError("branch not found")
)
