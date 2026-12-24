package schedulesout

import (
	"context"

	"github.com/AppeiYA/attendance-system/internal/schedules/domain"
)

// WorkScheduleFilter carries optional predicates for listing work schedules.
// A zero-value filter matches all schedules within the tenant.
type WorkScheduleFilter struct {
	// IsDefault, when non-nil, restricts results to default or non-default
	// schedules. A nil pointer means no filtering on this field.
	IsDefault *bool
}

// WorkScheduleRepository persists and retrieves the WorkSchedule aggregate,
// including the ScheduleDay and ShiftDefinition records that belong to it.
//
// WorkSchedule, ScheduleDay, and ShiftDefinition form a single aggregate.
// This one repository is responsible for all three; there is no separate
// ScheduleDayRepository or ShiftDefinitionRepository at the application-port
// level.
type WorkScheduleRepository interface {
	// Save persists a new work schedule together with its schedule days and
	// shift definitions.
	Save(ctx context.Context, schedule *domain.Schedule) error

	// FindByID returns the work schedule with the given ID within tenantID,
	// including its schedule days and their shift definitions.
	FindByID(ctx context.Context, tenantID, scheduleID string) (*domain.Schedule, error)

	// FindByName returns the work schedule whose name matches within tenantID,
	// or ErrWorkScheduleNotFound when no row matches.
	FindByName(ctx context.Context, tenantID, name string) (*domain.Schedule, error)

	// Update persists mutations to an existing work schedule.
	// It does not update the schedule days or shifts; use SaveScheduleDays for
	// those.
	Update(ctx context.Context, schedule *domain.Schedule) error

	// SaveScheduleDays replaces the schedule days (and their nested shift
	// definitions) for the given work schedule. Existing days not present in
	// the provided slice are removed.
	SaveScheduleDays(ctx context.Context, tenantID, scheduleID string, days []*domain.ScheduleDay) error

	// ListByTenantID returns one page of work schedules belonging to tenantID,
	// restricted by filter. The caller must pass a normalized limit and offset.
	// Use CountByTenantID to obtain the total for pagination.
	ListByTenantID(ctx context.Context, tenantID string, filter WorkScheduleFilter, limit, offset int) ([]*domain.Schedule, error)

	// CountByTenantID returns the total number of work schedules matching
	// filter within tenantID.
	CountByTenantID(ctx context.Context, tenantID string, filter WorkScheduleFilter) (int, error)
}
