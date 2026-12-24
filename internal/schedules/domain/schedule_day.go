package domain

import (
	"strings"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidScheduleDayID         = customerrors.NewBadRequestError("invalid schedule day ID")
	ErrInvalidScheduleDayOfWeek     = customerrors.NewBadRequestError("day of week must be between 0 (Sunday) and 6 (Saturday)")
	ErrNonWorkingDayCannotHaveShift = customerrors.NewBadRequestError("a non-working day cannot have shift definitions")
	ErrShiftDefinitionRequired      = customerrors.NewBadRequestError("shift definition is required")
	ErrShiftDayMismatch             = customerrors.NewBadRequestError("shift definition does not belong to this schedule day")
	ErrShiftTenantMismatch          = customerrors.NewBadRequestError("shift definition does not belong to this tenant")
	ErrShiftAlreadyExists           = customerrors.NewConflictError("shift definition already exists on this schedule day")
)

type DayOfWeek int

const (
	Sunday DayOfWeek = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

func NewDayOfWeek(value int) (DayOfWeek, error) {
	if value < int(Sunday) || value > int(Saturday) {
		return -1, ErrInvalidScheduleDayOfWeek
	}
	return DayOfWeek(value), nil
}

func (d DayOfWeek) IsValid() bool {
	return d >= Sunday && d <= Saturday
}

func (d DayOfWeek) Int() int {
	return int(d)
}

func (d DayOfWeek) String() string {
	switch d {
	case Sunday:
		return "Sunday"
	case Monday:
		return "Monday"
	case Tuesday:
		return "Tuesday"
	case Wednesday:
		return "Wednesday"
	case Thursday:
		return "Thursday"
	case Friday:
		return "Friday"
	case Saturday:
		return "Saturday"
	default:
		return "Unknown"
	}
}

type ScheduleDay struct {
	id           string
	tenantID     string
	scheduleID   string
	dayOfWeek    DayOfWeek
	isWorkingDay bool
	shifts       []*ShiftDefinition
}

func NewScheduleDay(
	id string,
	tenantID string,
	scheduleID string,
	dayOfWeek DayOfWeek,
	isWorkingDay bool,
) (*ScheduleDay, error) {
	if !hasIDPrefix(id, shareddomain.ScheduleDayIDPrefix) {
		return nil, ErrInvalidScheduleDayID
	}
	if strings.TrimSpace(tenantID) == "" {
		return nil, ErrTenantIDCannotBeEmpty
	}
	if !hasIDPrefix(scheduleID, shareddomain.ScheduleIDPrefix) {
		return nil, ErrInvalidScheduleID
	}
	if !dayOfWeek.IsValid() {
		return nil, ErrInvalidScheduleDayOfWeek
	}

	return &ScheduleDay{
		id:           id,
		tenantID:     tenantID,
		scheduleID:   scheduleID,
		dayOfWeek:    dayOfWeek,
		isWorkingDay: isWorkingDay,
	}, nil
}

// ReconstituteScheduleDay rebuilds a schedule day from persisted columns and
// validates every invariant, including any attached shift definitions.
func ReconstituteScheduleDay(
	id string,
	tenantID string,
	scheduleID string,
	dayOfWeek int,
	isWorkingDay bool,
	shifts []*ShiftDefinition,
) (*ScheduleDay, error) {
	dow, err := NewDayOfWeek(dayOfWeek)
	if err != nil {
		return nil, err
	}
	day, err := NewScheduleDay(id, tenantID, scheduleID, dow, isWorkingDay)
	if err != nil {
		return nil, err
	}
	for _, shift := range shifts {
		if err := day.AddShift(shift); err != nil {
			return nil, err
		}
	}
	return day, nil
}

func hasIDPrefix(id, prefix string) bool {
	return id != "" && strings.HasPrefix(id, prefix+"-")
}

func (sd *ScheduleDay) ID() string {
	return sd.id
}

func (sd *ScheduleDay) TenantID() string {
	return sd.tenantID
}

func (sd *ScheduleDay) ScheduleID() string {
	return sd.scheduleID
}

func (sd *ScheduleDay) DayOfWeek() DayOfWeek {
	return sd.dayOfWeek
}

func (sd *ScheduleDay) IsWorkingDay() bool {
	return sd.isWorkingDay
}

// Shifts returns a defensive copy of the schedule day's shift definitions.
func (sd *ScheduleDay) Shifts() []*ShiftDefinition {
	if len(sd.shifts) == 0 {
		return nil
	}
	out := make([]*ShiftDefinition, len(sd.shifts))
	copy(out, sd.shifts)
	return out
}

func (sd *ScheduleDay) SetWorkingDay(isWorkingDay bool) error {
	if !isWorkingDay && len(sd.shifts) > 0 {
		return ErrNonWorkingDayCannotHaveShift
	}
	sd.isWorkingDay = isWorkingDay
	return nil
}

func (sd *ScheduleDay) AddShift(shift *ShiftDefinition) error {
	if !sd.isWorkingDay {
		return ErrNonWorkingDayCannotHaveShift
	}
	if shift == nil {
		return ErrShiftDefinitionRequired
	}
	if shift.TenantID() != sd.tenantID {
		return ErrShiftTenantMismatch
	}
	if shift.ScheduleDayID() != sd.id {
		return ErrShiftDayMismatch
	}
	for _, existing := range sd.shifts {
		if existing.ID() == shift.ID() {
			return ErrShiftAlreadyExists
		}
	}
	sd.shifts = append(sd.shifts, shift)
	return nil
}

func (sd *ScheduleDay) RemoveShift(shiftID string) bool {
	for i, existing := range sd.shifts {
		if existing.ID() == shiftID {
			sd.shifts = append(sd.shifts[:i], sd.shifts[i+1:]...)
			return true
		}
	}
	return false
}
