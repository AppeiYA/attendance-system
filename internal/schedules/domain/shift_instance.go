package domain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidShiftInstanceID = customerrors.NewBadRequestError("invalid shift instance ID")
	ErrInvalidBranchID        = customerrors.NewBadRequestError("invalid branch ID")
	ErrStartsAtRequired       = customerrors.NewBadRequestError("shift instance start timestamp is required")
	ErrEndsAtRequired         = customerrors.NewBadRequestError("shift instance end timestamp is required")
	ErrEndsAtNotAfterStartsAt = customerrors.NewBadRequestError("shift instance end timestamp must be strictly after the start timestamp")
)

// ShiftInstance represents a specific, resolved occurrence of a shift for one
// employee. Its start and end timestamps are stored in UTC and may cross
// midnight to represent overnight shifts naturally.
//
// All cross-domain references are plain identifiers. The application layer is
// responsible for verifying that the referenced records exist and belong to the
// same tenant.
type ShiftInstance struct {
	id                string
	tenantID          string
	workScheduleID    string
	shiftDefinitionID string
	employeeID        string
	branchID          string
	startsAt          time.Time
	endsAt            time.Time
	createdAt         time.Time
	updatedAt         time.Time
}

// NewShiftInstance creates a validated shift instance from resolved timestamps.
func NewShiftInstance(
	id string,
	tenantID string,
	workScheduleID string,
	shiftDefinitionID string,
	employeeID string,
	branchID string,
	startsAt time.Time,
	endsAt time.Time,
) (*ShiftInstance, error) {
	if err := validateShiftInstanceIdentifiers(id, tenantID, workScheduleID, shiftDefinitionID, employeeID, branchID); err != nil {
		return nil, err
	}
	if err := validateShiftInstanceTimestamps(startsAt, endsAt); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &ShiftInstance{
		id:                id,
		tenantID:          tenantID,
		workScheduleID:    workScheduleID,
		shiftDefinitionID: shiftDefinitionID,
		employeeID:        employeeID,
		branchID:          branchID,
		startsAt:          startsAt.UTC(),
		endsAt:            endsAt.UTC(),
		createdAt:         now,
		updatedAt:         now,
	}, nil
}

// ReconstituteShiftInstance rebuilds a shift instance from persisted columns
// and validates every invariant so a corrupted row cannot enter the domain
// unnoticed.
func ReconstituteShiftInstance(
	id string,
	tenantID string,
	workScheduleID string,
	shiftDefinitionID string,
	employeeID string,
	branchID string,
	startsAt time.Time,
	endsAt time.Time,
	createdAt time.Time,
	updatedAt time.Time,
) (*ShiftInstance, error) {
	if err := validateShiftInstanceIdentifiers(id, tenantID, workScheduleID, shiftDefinitionID, employeeID, branchID); err != nil {
		return nil, err
	}
	if err := validateShiftInstanceTimestamps(startsAt, endsAt); err != nil {
		return nil, err
	}

	return &ShiftInstance{
		id:                id,
		tenantID:          tenantID,
		workScheduleID:    workScheduleID,
		shiftDefinitionID: shiftDefinitionID,
		employeeID:        employeeID,
		branchID:          branchID,
		startsAt:          startsAt.UTC(),
		endsAt:            endsAt.UTC(),
		createdAt:         createdAt.UTC(),
		updatedAt:         updatedAt.UTC(),
	}, nil
}

// ─── Getters ──────────────────────────────────────────────────────────────────

func (si *ShiftInstance) ID() string {
	return si.id
}

func (si *ShiftInstance) TenantID() string {
	return si.tenantID
}

func (si *ShiftInstance) WorkScheduleID() string {
	return si.workScheduleID
}

func (si *ShiftInstance) ShiftDefinitionID() string {
	return si.shiftDefinitionID
}

func (si *ShiftInstance) EmployeeID() string {
	return si.employeeID
}

func (si *ShiftInstance) BranchID() string {
	return si.branchID
}

func (si *ShiftInstance) StartsAt() time.Time {
	return si.startsAt
}

func (si *ShiftInstance) EndsAt() time.Time {
	return si.endsAt
}

func (si *ShiftInstance) CreatedAt() time.Time {
	return si.createdAt
}

func (si *ShiftInstance) UpdatedAt() time.Time {
	return si.updatedAt
}

// Duration returns the length of the shift instance.
func (si *ShiftInstance) Duration() time.Duration {
	return si.endsAt.Sub(si.startsAt)
}

// IsOvernight reports whether the shift crosses midnight in UTC.
func (si *ShiftInstance) IsOvernight() bool {
	startDay := si.startsAt.UTC().Truncate(24 * time.Hour)
	endDay := si.endsAt.UTC().Truncate(24 * time.Hour)
	return endDay.After(startDay)
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func validateShiftInstanceIdentifiers(
	id, tenantID, workScheduleID, shiftDefinitionID, employeeID, branchID string,
) error {
	if !hasIDPrefix(id, shareddomain.ShiftInstanceIDPrefix) {
		return ErrInvalidShiftInstanceID
	}
	if strings.TrimSpace(tenantID) == "" {
		return ErrTenantIDCannotBeEmpty
	}
	if !hasIDPrefix(workScheduleID, shareddomain.ScheduleIDPrefix) {
		return ErrInvalidScheduleID
	}
	if !hasIDPrefix(shiftDefinitionID, shareddomain.ShiftDefinitionIDPrefix) {
		return ErrInvalidShiftDefinitionID
	}
	if !hasIDPrefix(employeeID, shareddomain.EmployeeIDPrefix) {
		return ErrInvalidEmployeeID
	}
	if branchID != "" && !hasIDPrefix(branchID, shareddomain.OrganizationBranchIDPrefix) {
		return ErrInvalidBranchID
	}
	return nil
}

func validateShiftInstanceTimestamps(startsAt, endsAt time.Time) error {
	if startsAt.IsZero() {
		return ErrStartsAtRequired
	}
	if endsAt.IsZero() {
		return ErrEndsAtRequired
	}
	if !endsAt.After(startsAt) {
		return ErrEndsAtNotAfterStartsAt
	}
	return nil
}
