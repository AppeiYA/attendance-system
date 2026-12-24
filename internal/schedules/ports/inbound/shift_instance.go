package schedulesin

import (
	"context"
	"time"
)

// ─────────────────────────────────────────────────────────────
// Shared response type
// ─────────────────────────────────────────────────────────────

// ShiftInstanceResponse is the read model returned by shift-instance use cases.
type ShiftInstanceResponse struct {
	ID                string
	TenantID          string
	WorkScheduleID    string
	ShiftDefinitionID string
	EmployeeID        string
	BranchID          string
	StartsAt          time.Time
	EndsAt            time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// ─────────────────────────────────────────────────────────────
// GenerateShiftInstances
// ─────────────────────────────────────────────────────────────

// GenerateShiftInstancesRequest asks the application to materialize shift
// instances for one employee over a date range derived from the employee's
// active schedule assignment.
//
// The use case resolves the active WorkSchedule, iterates over the ScheduleDay
// and ShiftDefinition records for each calendar day in [From, Until], and
// persists a ShiftInstance for each matching shift definition.
// TenantID is injected from the authenticated session.
type GenerateShiftInstancesRequest struct {
	// TenantID is set by the HTTP handler from the authenticated session.
	TenantID   string
	EmployeeID string
	// From is the first calendar day (inclusive) for which to generate
	// instances. The time component is ignored; generation begins at the start
	// of this day.
	From time.Time
	// Until is the last calendar day (inclusive) for which to generate
	// instances. Must be >= From.
	Until time.Time
}

// GenerateShiftInstancesResponse reports how many instances were created.
type GenerateShiftInstancesResponse struct {
	EmployeeID       string
	InstancesCreated int
}

// GenerateShiftInstancesUseCase materializes shift instances for one employee
// over the given date range. It resolves the employee's active assignment,
// projects each working day's shift definitions into timestamped occurrences,
// and persists them in a single batch. It is idempotent: calling it twice for
// the same range must not create duplicates (the repository layer enforces
// this via a unique constraint).
type GenerateShiftInstancesUseCase interface {
	Execute(ctx context.Context, req GenerateShiftInstancesRequest) (*GenerateShiftInstancesResponse, error)
}

// ─────────────────────────────────────────────────────────────
// ListEmployeeShiftInstances
// ─────────────────────────────────────────────────────────────

const (
	ListShiftInstancesDefaultLimit = 50
	ListShiftInstancesMaxLimit     = 200
)

// ListEmployeeShiftInstancesRequest lists shift instances for one employee,
// optionally filtered by time range. The tenant is resolved from the context.
type ListEmployeeShiftInstancesRequest struct {
	EmployeeID string
	// From and Until are optional time-range filters on StartsAt.
	// A zero value means no bound on that side.
	From   time.Time
	Until  time.Time
	Limit  int
	Offset int
}

// Page returns normalized pagination values for repository calls.
func (r ListEmployeeShiftInstancesRequest) Page() (limit, offset int) {
	limit = r.Limit
	if limit <= 0 {
		limit = ListShiftInstancesDefaultLimit
	}
	if limit > ListShiftInstancesMaxLimit {
		limit = ListShiftInstancesMaxLimit
	}
	offset = r.Offset
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// ListEmployeeShiftInstancesResponse carries a page of shift instances and
// the total count.
type ListEmployeeShiftInstancesResponse struct {
	Instances []ShiftInstanceResponse
	Total     int
}

// ListEmployeeShiftInstancesUseCase returns a paginated list of shift
// instances for a given employee within the tenant resolved from the context.
type ListEmployeeShiftInstancesUseCase interface {
	Execute(ctx context.Context, req ListEmployeeShiftInstancesRequest) (*ListEmployeeShiftInstancesResponse, error)
}
