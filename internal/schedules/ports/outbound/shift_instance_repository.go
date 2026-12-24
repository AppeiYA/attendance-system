package schedulesout

import (
	"context"
	"time"

	"github.com/AppeiYA/attendance-system/internal/schedules/domain"
)

// ShiftInstanceFilter carries optional predicates for listing shift instances.
// A zero-value filter matches all instances within the tenant.
type ShiftInstanceFilter struct {
	// EmployeeID restricts results to instances for this employee.
	// An empty string means no filter on employee.
	EmployeeID string

	// WorkScheduleID restricts results to instances generated from this
	// schedule.
	WorkScheduleID string

	// ShiftDefinitionID restricts results to instances generated from this
	// shift definition.
	ShiftDefinitionID string

	// BranchID restricts results to instances at this branch.
	// An empty string means no filter on branch.
	BranchID string

	// From and Until define an inclusive time-range filter on StartsAt.
	// A zero From means no lower bound; a zero Until means no upper bound.
	From  time.Time
	Until time.Time
}

// ShiftInstanceRepository persists and retrieves ShiftInstance aggregates.
type ShiftInstanceRepository interface {
	// Save persists a new shift instance.
	Save(ctx context.Context, instance *domain.ShiftInstance) error

	// SaveBatch persists multiple shift instances in one operation.
	// Implementations should use a bulk insert for efficiency. Partial
	// failures must roll back the entire batch.
	SaveBatch(ctx context.Context, instances []*domain.ShiftInstance) error

	// FindByID returns the shift instance with the given ID within tenantID,
	// or ErrShiftInstanceNotFound when no row matches.
	FindByID(ctx context.Context, tenantID, instanceID string) (*domain.ShiftInstance, error)

	// ListByTenantID returns one page of shift instances belonging to
	// tenantID, restricted by filter. The caller must pass a normalized limit
	// and offset. Use CountByTenantID to obtain the total for pagination.
	ListByTenantID(ctx context.Context, tenantID string, filter ShiftInstanceFilter, limit, offset int) ([]*domain.ShiftInstance, error)

	// CountByTenantID returns the total number of shift instances matching
	// filter within tenantID.
	CountByTenantID(ctx context.Context, tenantID string, filter ShiftInstanceFilter) (int, error)
}
