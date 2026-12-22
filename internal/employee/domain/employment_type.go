package domain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidEmploymentType = customerrors.NewBadRequestError("Invalid employment type")
)

type EmploymentType string

const (
	EmploymentTypeFullTime EmploymentType = "FULL_TIME"
	EmploymentTypePartTime EmploymentType = "PART_TIME"
	EmploymentTypeContract EmploymentType = "CONTRACT"
	EmploymentTypeIntern   EmploymentType = "INTERN"
)

func (e EmploymentType) IsValid() bool {
	switch e {
	case EmploymentTypeFullTime, EmploymentTypePartTime, EmploymentTypeContract, EmploymentTypeIntern:
		return true
	}
	return false
}

func (e EmploymentType) String() string {
	return string(e)
}

func ParseEmploymentType(value string) (EmploymentType, error) {
	employmentType := EmploymentType(value)

	switch employmentType {
	case EmploymentTypeFullTime, EmploymentTypePartTime, EmploymentTypeContract, EmploymentTypeIntern:
		return employmentType, nil
	default:
		return "", ErrInvalidEmploymentType
	}
}
