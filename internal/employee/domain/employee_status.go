package domain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidEmployeeStatus = customerrors.NewBadRequestError("Invalid employee status")
)

type EmployeeStatus string

const (
	EmployeeStatusInvited     EmployeeStatus = "INVITED"
	EmployeeStatusActive      EmployeeStatus = "ACTIVE"
	EmployeeStatusOnLeave     EmployeeStatus = "ON_LEAVE"
	EmployeeStatusSuspended   EmployeeStatus = "SUSPENDED"
	EmployeeStatusDeactivated EmployeeStatus = "DEACTIVATED"
)

func (s EmployeeStatus) IsValid() bool {
	switch s {
	case EmployeeStatusInvited, EmployeeStatusActive, EmployeeStatusOnLeave, EmployeeStatusSuspended, EmployeeStatusDeactivated:
		return true
	}
	return false
}

func (s EmployeeStatus) String() string {
	return string(s)
}

func (s EmployeeStatus) CanTransitionTo(target EmployeeStatus) bool {
	if !s.IsValid() || !target.IsValid() {
		return false
	}
	if s == target {
		return true
	}

	switch s {
	case EmployeeStatusInvited:
		return target == EmployeeStatusActive || target == EmployeeStatusDeactivated
	case EmployeeStatusActive:
		return target == EmployeeStatusOnLeave || target == EmployeeStatusSuspended || target == EmployeeStatusDeactivated
	case EmployeeStatusOnLeave, EmployeeStatusSuspended:
		return target == EmployeeStatusActive || target == EmployeeStatusDeactivated
	case EmployeeStatusDeactivated:
		return false
	default:
		return false
	}
}

func ParseEmployeeStatus(value string) (EmployeeStatus, error) {
	status := EmployeeStatus(value)

	switch status {
	case EmployeeStatusInvited, EmployeeStatusActive, EmployeeStatusOnLeave, EmployeeStatusSuspended, EmployeeStatusDeactivated:
		return status, nil
	default:
		return "", ErrInvalidEmployeeStatus
	}
}
