package departmentdomain

import (
	"strings"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidDepartmentName = customerrors.NewBadRequestError("Invalid department name")
	ErrDepartmentNameTooLong = customerrors.NewBadRequestError("Department name is too long")
)

type DepartmentName struct {
	value string
}

func NewDepartmentName(value string) (*DepartmentName, error) {
	if strings.TrimSpace(value) == "" {
		return nil, ErrInvalidDepartmentName
	}
	if len(value) > 100 {
		return nil, ErrDepartmentNameTooLong
	}
	return &DepartmentName{
		value: value,
	}, nil
}

func (dn *DepartmentName) Value() string {
	if dn == nil {
		return ""
	}
	return dn.value
}
