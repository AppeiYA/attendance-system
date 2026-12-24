package schedulesin

import "context"

// ─────────────────────────────────────────────────────────────
// Shared sub-types
// ─────────────────────────────────────────────────────────────

// ShiftDefinitionInput carries the fields for one shift definition when
// configuring the days of a schedule. It is embedded in ConfigureScheduleDays.
type ShiftDefinitionInput struct {
	// ID is optional. When provided it updates an existing shift definition;
	// when empty a new one is created.
	ID            string
	Name          string
	StartTime     string // "HH:MM" in 24-hour format
	EndTime       string // "HH:MM" in 24-hour format
	EndsNextDay   bool
	BreakMinutes  int
	GraceMinutes  int
}

// ScheduleDayInput carries the configuration for one day of the week when
// setting up or replacing a schedule's day configuration.
type ScheduleDayInput struct {
	// ID is optional. When provided it updates an existing schedule day;
	// when empty a new one is created.
	ID           string
	DayOfWeek    int // 0 = Sunday … 6 = Saturday
	IsWorkingDay bool
	Shifts       []ShiftDefinitionInput
}

// ShiftDefinitionResponse is the read model for one shift definition.
type ShiftDefinitionResponse struct {
	ID            string
	TenantID      string
	ScheduleDayID string
	Name          string
	StartTime     string
	EndTime       string
	EndsNextDay   bool
	BreakMinutes  int
	GraceMinutes  int
}

// ScheduleDayResponse is the read model for one schedule day.
type ScheduleDayResponse struct {
	ID           string
	TenantID     string
	ScheduleID   string
	DayOfWeek    int
	IsWorkingDay bool
	Shifts       []ShiftDefinitionResponse
}

// ─────────────────────────────────────────────────────────────
// ConfigureScheduleDays
// ─────────────────────────────────────────────────────────────

// ConfigureScheduleDaysRequest replaces the full set of schedule days (and
// their nested shift definitions) for one work schedule. Callers supply all
// seven days; any day absent from the slice is treated as non-working.
// TenantID is injected from the authenticated session.
type ConfigureScheduleDaysRequest struct {
	// TenantID is set by the HTTP handler from the authenticated session.
	TenantID   string
	ScheduleID string
	Days       []ScheduleDayInput
}

// ConfigureScheduleDaysResponse confirms the saved configuration.
type ConfigureScheduleDaysResponse struct {
	ScheduleID string
	Days       []ScheduleDayResponse
}

// ConfigureScheduleDaysUseCase replaces the working-day configuration of a
// schedule in one atomic operation. It is used both for the initial setup of
// a new schedule and for subsequent changes.
type ConfigureScheduleDaysUseCase interface {
	Execute(ctx context.Context, req ConfigureScheduleDaysRequest) (*ConfigureScheduleDaysResponse, error)
}

// ─────────────────────────────────────────────────────────────
// GetScheduleDays
// ─────────────────────────────────────────────────────────────

// GetScheduleDaysResponse returns all schedule days and their shift
// definitions for one work schedule.
type GetScheduleDaysResponse struct {
	ScheduleID string
	Days       []ScheduleDayResponse
}

// GetScheduleDaysUseCase retrieves the full day and shift configuration of a
// single work schedule. The tenant is resolved from the context.
type GetScheduleDaysUseCase interface {
	Execute(ctx context.Context, scheduleID string) (*GetScheduleDaysResponse, error)
}
