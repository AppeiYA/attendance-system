package schedulesin

import (
	"context"
	"time"
)

// ─────────────────────────────────────────────────────────────
// Shared response type
// ─────────────────────────────────────────────────────────────

// WorkScheduleResponse is the read model returned by all work-schedule use
// cases. It carries primitive types so the HTTP layer never imports the domain.
type WorkScheduleResponse struct {
	ID          string
	TenantID    string
	Name        string
	Description string
	IsDefault   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ─────────────────────────────────────────────────────────────
// CreateWorkSchedule
// ─────────────────────────────────────────────────────────────

// CreateWorkScheduleRequest carries the fields supplied by an authenticated
// tenant administrator when creating a new work schedule.
// TenantID is injected from the authenticated session, never from the body.
type CreateWorkScheduleRequest struct {
	// TenantID is set by the HTTP handler from the authenticated session.
	TenantID    string
	Name        string
	Description string
	// IsDefault marks this schedule as the tenant's default. The use case is
	// responsible for un-defaulting any previously default schedule when this
	// is true.
	IsDefault bool
}

// CreateWorkScheduleUseCase creates a new work schedule for a tenant.
type CreateWorkScheduleUseCase interface {
	Execute(ctx context.Context, req CreateWorkScheduleRequest) (*WorkScheduleResponse, error)
}

// ─────────────────────────────────────────────────────────────
// UpdateWorkSchedule
// ─────────────────────────────────────────────────────────────

// UpdateWorkScheduleRequest carries the mutable fields of a work schedule.
// TenantID is injected from the authenticated session.
type UpdateWorkScheduleRequest struct {
	// TenantID is set by the HTTP handler from the authenticated session.
	TenantID   string
	ScheduleID string
	Name       string
	Description string
	IsDefault  bool
}

// UpdateWorkScheduleUseCase modifies the name, description, or default flag
// of an existing work schedule.
type UpdateWorkScheduleUseCase interface {
	Execute(ctx context.Context, req UpdateWorkScheduleRequest) (*WorkScheduleResponse, error)
}

// ─────────────────────────────────────────────────────────────
// GetWorkSchedule
// ─────────────────────────────────────────────────────────────

// GetWorkScheduleUseCase retrieves a single work schedule by ID.
// The tenant is resolved from the authenticated session context.
type GetWorkScheduleUseCase interface {
	Execute(ctx context.Context, scheduleID string) (*WorkScheduleResponse, error)
}

// ─────────────────────────────────────────────────────────────
// ListWorkSchedules
// ─────────────────────────────────────────────────────────────

const (
	ListWorkSchedulesDefaultLimit = 50
	ListWorkSchedulesMaxLimit     = 100
)

// ListWorkSchedulesRequest carries the pagination and filter parameters for
// listing work schedules within a tenant.
type ListWorkSchedulesRequest struct {
	Limit  int
	Offset int
	// IsDefault, when non-nil, filters by default status.
	IsDefault *bool
}

// Page returns normalized pagination values for repository calls.
func (r ListWorkSchedulesRequest) Page() (limit, offset int) {
	limit = r.Limit
	if limit <= 0 {
		limit = ListWorkSchedulesDefaultLimit
	}
	if limit > ListWorkSchedulesMaxLimit {
		limit = ListWorkSchedulesMaxLimit
	}
	offset = r.Offset
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// ListWorkSchedulesResponse carries a page of work schedules and the total
// count for client-side pagination.
type ListWorkSchedulesResponse struct {
	Schedules []WorkScheduleResponse `json:"schedules"`
	Total     int                    `json:"total"`
}

// ListWorkSchedulesUseCase returns a paginated list of work schedules for the
// tenant resolved from the context.
type ListWorkSchedulesUseCase interface {
	Execute(ctx context.Context, req ListWorkSchedulesRequest) (*ListWorkSchedulesResponse, error)
}
