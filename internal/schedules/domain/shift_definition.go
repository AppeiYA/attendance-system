package domain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidShiftDefinitionID  = customerrors.NewBadRequestError("invalid shift definition ID")
	ErrShiftNameEmpty            = customerrors.NewBadRequestError("shift name cannot be empty")
	ErrShiftNameTooLong          = customerrors.NewBadRequestError("shift name cannot exceed 100 characters")
	ErrEndTimeBeforeStartTime    = customerrors.NewBadRequestError("shift end time cannot come before start time")
	ErrShiftStartAndEndEqual     = customerrors.NewBadRequestError("shift start and end times cannot be equal unless ends_next_day is true")
	ErrInvalidBreakDuration      = customerrors.NewBadRequestError("break duration cannot be negative")
	ErrBreakExceedsShiftDuration = customerrors.NewBadRequestError("break duration cannot exceed shift duration")
	ErrInvalidGracePeriod        = customerrors.NewBadRequestError("grace period cannot be negative")
	ErrGraceExceedsShiftDuration = customerrors.NewBadRequestError("grace period cannot exceed shift duration")
)

const maxShiftNameLength = 100

// ShiftDefinition represents a recurring working period belonging to a ScheduleDay.
type ShiftDefinition struct {
	id            string
	tenantID      string
	scheduleDayID string
	name          string
	startTime     LocalTime
	endTime       LocalTime
	endsNextDay   bool
	breakDuration time.Duration
	gracePeriod   time.Duration
}

func NewShiftDefinition(
	id string,
	tenantID string,
	scheduleDayID string,
	name string,
	startTime LocalTime,
	endTime LocalTime,
	endsNextDay bool,
	breakDuration time.Duration,
	gracePeriod time.Duration,
) (*ShiftDefinition, error) {
	if !hasIDPrefix(id, shareddomain.ShiftDefinitionIDPrefix) {
		return nil, ErrInvalidShiftDefinitionID
	}
	if strings.TrimSpace(tenantID) == "" {
		return nil, ErrTenantIDCannotBeEmpty
	}
	if !hasIDPrefix(scheduleDayID, shareddomain.ScheduleDayIDPrefix) {
		return nil, ErrInvalidScheduleDayID
	}
	normalizedName, err := validateShiftName(name)
	if err != nil {
		return nil, err
	}
	if err := validateShiftDefinitionRules(startTime, endTime, endsNextDay, breakDuration, gracePeriod); err != nil {
		return nil, err
	}

	return &ShiftDefinition{
		id:            id,
		tenantID:      tenantID,
		scheduleDayID: scheduleDayID,
		name:          normalizedName,
		startTime:     startTime,
		endTime:       endTime,
		endsNextDay:   endsNextDay,
		breakDuration: breakDuration,
		gracePeriod:   gracePeriod,
	}, nil
}

// ReconstituteShiftDefinition rebuilds a shift definition from persisted columns
// and validates every invariant.
func ReconstituteShiftDefinition(
	id string,
	tenantID string,
	scheduleDayID string,
	name string,
	startTime string,
	endTime string,
	endsNextDay bool,
	breakDuration time.Duration,
	gracePeriod time.Duration,
) (*ShiftDefinition, error) {
	parsedStart, err := ParseLocalTime(startTime)
	if err != nil {
		return nil, err
	}
	parsedEnd, err := ParseLocalTime(endTime)
	if err != nil {
		return nil, err
	}
	return NewShiftDefinition(
		id,
		tenantID,
		scheduleDayID,
		name,
		parsedStart,
		parsedEnd,
		endsNextDay,
		breakDuration,
		gracePeriod,
	)
}

func validateShiftName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", ErrShiftNameEmpty
	}
	if len(trimmed) > maxShiftNameLength {
		return "", ErrShiftNameTooLong
	}
	return trimmed, nil
}

func calculateShiftDuration(startTime, endTime LocalTime, endsNextDay bool) (time.Duration, error) {
	if !startTime.IsValid() || !endTime.IsValid() {
		return 0, ErrInvalidLocalTime
	}

	startMinutes := startTime.MinutesSinceMidnight()
	endMinutes := endTime.MinutesSinceMidnight()
	if endsNextDay {
		return time.Duration((24*60-startMinutes)+endMinutes) * time.Minute, nil
	}
	if endMinutes < startMinutes {
		return 0, ErrEndTimeBeforeStartTime
	}
	if endMinutes == startMinutes {
		return 0, ErrShiftStartAndEndEqual
	}
	return time.Duration(endMinutes-startMinutes) * time.Minute, nil
}

func validateShiftDefinitionRules(
	startTime LocalTime,
	endTime LocalTime,
	endsNextDay bool,
	breakDuration time.Duration,
	gracePeriod time.Duration,
) error {
	if breakDuration < 0 {
		return ErrInvalidBreakDuration
	}
	if gracePeriod < 0 {
		return ErrInvalidGracePeriod
	}

	shiftDuration, err := calculateShiftDuration(startTime, endTime, endsNextDay)
	if err != nil {
		return err
	}
	if breakDuration > shiftDuration {
		return ErrBreakExceedsShiftDuration
	}
	if gracePeriod > shiftDuration {
		return ErrGraceExceedsShiftDuration
	}
	return nil
}

func (sd *ShiftDefinition) ID() string {
	return sd.id
}

func (sd *ShiftDefinition) TenantID() string {
	return sd.tenantID
}

func (sd *ShiftDefinition) ScheduleDayID() string {
	return sd.scheduleDayID
}

func (sd *ShiftDefinition) Name() string {
	return sd.name
}

func (sd *ShiftDefinition) StartTime() LocalTime {
	return sd.startTime
}

func (sd *ShiftDefinition) EndTime() LocalTime {
	return sd.endTime
}

func (sd *ShiftDefinition) EndsNextDay() bool {
	return sd.endsNextDay
}

func (sd *ShiftDefinition) BreakDuration() time.Duration {
	return sd.breakDuration
}

func (sd *ShiftDefinition) GracePeriod() time.Duration {
	return sd.gracePeriod
}

func (sd *ShiftDefinition) Duration() time.Duration {
	duration, err := calculateShiftDuration(sd.startTime, sd.endTime, sd.endsNextDay)
	if err != nil {
		return 0
	}
	return duration
}

func (sd *ShiftDefinition) Rename(name string) error {
	normalizedName, err := validateShiftName(name)
	if err != nil {
		return err
	}
	sd.name = normalizedName
	return nil
}

func (sd *ShiftDefinition) UpdateTiming(
	startTime LocalTime,
	endTime LocalTime,
	endsNextDay bool,
	breakDuration time.Duration,
	gracePeriod time.Duration,
) error {
	if err := validateShiftDefinitionRules(startTime, endTime, endsNextDay, breakDuration, gracePeriod); err != nil {
		return err
	}
	sd.startTime = startTime
	sd.endTime = endTime
	sd.endsNextDay = endsNextDay
	sd.breakDuration = breakDuration
	sd.gracePeriod = gracePeriod
	return nil
}
