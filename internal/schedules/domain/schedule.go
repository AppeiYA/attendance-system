package domain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrScheduleNameEmpty          = customerrors.NewBadRequestError("schedule name cannot be empty")
	ErrScheduleNameTooLong        = customerrors.NewBadRequestError("schedule name cannot exceed 100 characters")
	ErrScheduleDescriptionTooLong = customerrors.NewBadRequestError("schedule description cannot exceed 500 characters")
	ErrInvalidScheduleID          = customerrors.NewBadRequestError("invalid schedule ID")
	ErrTenantIDCannotBeEmpty      = customerrors.NewBadRequestError("tenant ID cannot be empty")
	ErrScheduleNameRequired       = customerrors.NewBadRequestError("schedule name is required")
)

type ScheduleName struct {
	value string
}

func NewScheduleName(value string) (*ScheduleName, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, ErrScheduleNameEmpty
	}

	if len(trimmed) > 100 {
		return nil, ErrScheduleNameTooLong
	}
	return &ScheduleName{value: trimmed}, nil
}

func (sn *ScheduleName) Value() string {
	if sn == nil {
		return ""
	}
	return sn.value
}

func (sn *ScheduleName) IsZero() bool {
	return sn == nil || sn.value == ""
}

type ScheduleDescription struct {
	value string
}

func NewScheduleDescription(value string) (*ScheduleDescription, error) {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) > 500 {
		return nil, ErrScheduleDescriptionTooLong
	}
	return &ScheduleDescription{value: trimmed}, nil
}

func (sd *ScheduleDescription) Value() string {
	if sd == nil {
		return ""
	}
	return sd.value
}

func (sd *ScheduleDescription) IsZero() bool {
	return sd == nil || sd.value == ""
}

type Schedule struct {
	id          string
	tenantId    string
	name        *ScheduleName
	description *ScheduleDescription
	isDefault   bool
	createdAt   time.Time
	updatedAt   time.Time
}

func NewSchedule(id string, tenantId string, name *ScheduleName, description *ScheduleDescription, isDefault bool) (*Schedule, error) {
	if !hasIDPrefix(id, shareddomain.ScheduleIDPrefix) {
		return nil, ErrInvalidScheduleID
	}
	if strings.TrimSpace(tenantId) == "" {
		return nil, ErrTenantIDCannotBeEmpty
	}
	if name == nil || name.IsZero() {
		return nil, ErrScheduleNameRequired
	}
	if description != nil && description.IsZero() {
		description = nil
	}

	now := time.Now().UTC()

	return &Schedule{
		id:          id,
		tenantId:    tenantId,
		name:        name,
		description: description,
		isDefault:   isDefault,
		createdAt:   now,
		updatedAt:   now,
	}, nil
}

// ReconstituteSchedule rebuilds a schedule from persisted columns. It validates
// every stored value so a corrupted row cannot enter the domain unnoticed.
func ReconstituteSchedule(
	id,
	tenantID,
	name,
	description string,
	isDefault bool,
	createdAt,
	updatedAt time.Time,
) (*Schedule, error) {
	if !hasIDPrefix(id, shareddomain.ScheduleIDPrefix) {
		return nil, ErrInvalidScheduleID
	}
	if strings.TrimSpace(tenantID) == "" {
		return nil, ErrTenantIDCannotBeEmpty
	}

	scheduleName, err := NewScheduleName(name)
	if err != nil {
		return nil, err
	}

	var scheduleDescription *ScheduleDescription
	if description != "" {
		scheduleDescription, err = NewScheduleDescription(description)
		if err != nil {
			return nil, err
		}
	}

	return &Schedule{
		id:          id,
		tenantId:    tenantID,
		name:        scheduleName,
		description: scheduleDescription,
		isDefault:   isDefault,
		createdAt:   createdAt.UTC(),
		updatedAt:   updatedAt.UTC(),
	}, nil
}

func (s *Schedule) ID() string {
	return s.id
}

func (s *Schedule) TenantID() string {
	return s.tenantId
}

func (s *Schedule) Name() *ScheduleName {
	return s.name
}

func (s *Schedule) Description() *ScheduleDescription {
	return s.description
}

func (s *Schedule) IsDefault() bool {
	return s.isDefault
}

func (s *Schedule) CreatedAt() time.Time {
	return s.createdAt
}

func (s *Schedule) UpdatedAt() time.Time {
	return s.updatedAt
}

func (s *Schedule) UpdateDetails(name *ScheduleName, description *ScheduleDescription) error {
	if name == nil || name.IsZero() {
		return ErrScheduleNameRequired
	}
	if description != nil && description.IsZero() {
		description = nil
	}
	s.name = name
	s.description = description
	s.touch()
	return nil
}

func (s *Schedule) SetDefault(isDefault bool) {
	if s.isDefault == isDefault {
		return
	}
	s.isDefault = isDefault
	s.touch()
}

func (s *Schedule) touch() {
	s.updatedAt = time.Now().UTC()
}
