package domain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidAssignmentID      = customerrors.NewBadRequestError("invalid employee schedule assignment ID")
	ErrInvalidEmployeeID        = customerrors.NewBadRequestError("invalid employee ID")
	ErrEffectiveFromRequired    = customerrors.NewBadRequestError("effective start date is required")
	ErrEffectiveUntilBeforeFrom = customerrors.NewBadRequestError("effective end date cannot be before the start date")
	ErrAssignmentPeriodOverlap  = customerrors.NewConflictError("assignment period overlaps with an existing assignment")
)

// EmployeeScheduleAssignment records that a given employee follows a specific
// WorkSchedule for a defined (possibly open-ended) period.
//
// Cross-domain references (employee, work schedule, tenant) are carried as
// plain identifiers only. Existence and tenant-consistency checks are the
// responsibility of the application layer.
type EmployeeScheduleAssignment struct {
	id             string
	tenantID       string
	employeeID     string
	workScheduleID string
	effectiveFrom  time.Time
	effectiveUntil time.Time // zero value means open-ended
	createdAt      time.Time
	updatedAt      time.Time
}

// NewEmployeeScheduleAssignment creates a validated assignment from user input.
// effectiveUntil may be the zero time.Time to represent an open-ended period.
func NewEmployeeScheduleAssignment(
	id string,
	tenantID string,
	employeeID string,
	workScheduleID string,
	effectiveFrom time.Time,
	effectiveUntil time.Time,
) (*EmployeeScheduleAssignment, error) {
	if err := validateAssignmentIdentifiers(id, tenantID, employeeID, workScheduleID); err != nil {
		return nil, err
	}
	if effectiveFrom.IsZero() {
		return nil, ErrEffectiveFromRequired
	}
	if !effectiveUntil.IsZero() && effectiveUntil.Before(effectiveFrom) {
		return nil, ErrEffectiveUntilBeforeFrom
	}

	now := time.Now().UTC()
	return &EmployeeScheduleAssignment{
		id:             id,
		tenantID:       tenantID,
		employeeID:     employeeID,
		workScheduleID: workScheduleID,
		effectiveFrom:  effectiveFrom.UTC(),
		effectiveUntil: normalizeOptionalTime(effectiveUntil),
		createdAt:      now,
		updatedAt:      now,
	}, nil
}

// ReconstituteEmployeeScheduleAssignment rebuilds an assignment from persisted
// columns. It validates every invariant so a corrupted row cannot enter the
// domain unnoticed.
func ReconstituteEmployeeScheduleAssignment(
	id string,
	tenantID string,
	employeeID string,
	workScheduleID string,
	effectiveFrom time.Time,
	effectiveUntil time.Time,
	createdAt time.Time,
	updatedAt time.Time,
) (*EmployeeScheduleAssignment, error) {
	if err := validateAssignmentIdentifiers(id, tenantID, employeeID, workScheduleID); err != nil {
		return nil, err
	}
	if effectiveFrom.IsZero() {
		return nil, ErrEffectiveFromRequired
	}
	if !effectiveUntil.IsZero() && effectiveUntil.Before(effectiveFrom) {
		return nil, ErrEffectiveUntilBeforeFrom
	}

	return &EmployeeScheduleAssignment{
		id:             id,
		tenantID:       tenantID,
		employeeID:     employeeID,
		workScheduleID: workScheduleID,
		effectiveFrom:  effectiveFrom.UTC(),
		effectiveUntil: normalizeOptionalTime(effectiveUntil),
		createdAt:      createdAt.UTC(),
		updatedAt:      updatedAt.UTC(),
	}, nil
}

// OverlapsWith reports whether this assignment's period overlaps with other's.
// Two assignments overlap when neither ends strictly before the other begins.
// An open-ended assignment (zero effectiveUntil) overlaps with any period
// that starts on or after this one's effectiveFrom.
func (a *EmployeeScheduleAssignment) OverlapsWith(other *EmployeeScheduleAssignment) bool {
	// other starts after this one ends → no overlap
	if !a.effectiveUntil.IsZero() && !other.effectiveFrom.Before(a.effectiveUntil.Add(1)) {
		return false
	}
	// this starts after other ends → no overlap
	if !other.effectiveUntil.IsZero() && !a.effectiveFrom.Before(other.effectiveUntil.Add(1)) {
		return false
	}
	return true
}

// ─── Getters ──────────────────────────────────────────────────────────────────

func (a *EmployeeScheduleAssignment) ID() string {
	return a.id
}

func (a *EmployeeScheduleAssignment) TenantID() string {
	return a.tenantID
}

func (a *EmployeeScheduleAssignment) EmployeeID() string {
	return a.employeeID
}

func (a *EmployeeScheduleAssignment) WorkScheduleID() string {
	return a.workScheduleID
}

func (a *EmployeeScheduleAssignment) EffectiveFrom() time.Time {
	return a.effectiveFrom
}

// EffectiveUntil returns the end date of the assignment period.
// A zero time.Time means the assignment is open-ended.
func (a *EmployeeScheduleAssignment) EffectiveUntil() time.Time {
	return a.effectiveUntil
}

func (a *EmployeeScheduleAssignment) IsOpenEnded() bool {
	return a.effectiveUntil.IsZero()
}

func (a *EmployeeScheduleAssignment) CreatedAt() time.Time {
	return a.createdAt
}

func (a *EmployeeScheduleAssignment) UpdatedAt() time.Time {
	return a.updatedAt
}

// ─── Mutations ────────────────────────────────────────────────────────────────

// Close sets an end date on a previously open-ended assignment.
// The end date must not precede the assignment's start date.
func (a *EmployeeScheduleAssignment) Close(effectiveUntil time.Time) error {
	if effectiveUntil.IsZero() {
		return ErrEffectiveFromRequired // reusing "required" intent; end date must be a real date
	}
	if effectiveUntil.Before(a.effectiveFrom) {
		return ErrEffectiveUntilBeforeFrom
	}
	a.effectiveUntil = effectiveUntil.UTC()
	a.updatedAt = time.Now().UTC()
	return nil
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func validateAssignmentIdentifiers(id, tenantID, employeeID, workScheduleID string) error {
	if !hasIDPrefix(id, shareddomain.EmployeeScheduleAssignmentIDPrefix) {
		return ErrInvalidAssignmentID
	}
	if strings.TrimSpace(tenantID) == "" {
		return ErrTenantIDCannotBeEmpty
	}
	if !hasIDPrefix(employeeID, shareddomain.EmployeeIDPrefix) {
		return ErrInvalidEmployeeID
	}
	if !hasIDPrefix(workScheduleID, shareddomain.ScheduleIDPrefix) {
		return ErrInvalidScheduleID
	}
	return nil
}

// normalizeOptionalTime converts a non-zero time to UTC and leaves a zero time
// unchanged so that the zero value continues to signal "open-ended".
func normalizeOptionalTime(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.UTC()
}
