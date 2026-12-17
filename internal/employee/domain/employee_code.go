package domain

import (
	"regexp"
	"strings"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrEmptyEmployeeCode   = customerrors.NewBadRequestError("Employee code cannot be empty")
	ErrInvalidEmployeeCode = customerrors.NewBadRequestError("Invalid employee code format")
)

type EmployeeCode struct {
	value string
}

var employeeCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{2,19}$`)

func NewEmployeeCode(value string) (*EmployeeCode, error) {
	value = strings.ToUpper(strings.TrimSpace(value))

	if value == "" {
		return nil, ErrEmptyEmployeeCode
	}

	if !employeeCodePattern.MatchString(value) {
		return nil, ErrInvalidEmployeeCode
	}

	return &EmployeeCode{value: value}, nil
}

func (c *EmployeeCode) Value() string {
	if c == nil {
		return ""
	}
	return c.value
}

func (c *EmployeeCode) IsZero() bool {
	return c == nil || c.value == ""
}

func (c *EmployeeCode) Equals(other *EmployeeCode) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.value == other.value
}
