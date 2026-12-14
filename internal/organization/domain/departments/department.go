package departmentdomain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidDepartmentID    = customerrors.NewBadRequestError("Invalid department ID")
	ErrInvalidTenantID        = customerrors.NewBadRequestError("Invalid tenant ID")
	ErrDepartmentNameRequired = customerrors.NewBadRequestError("Department name is required")
)

type Department struct {
	id        string
	tenantID  string
	name      *DepartmentName
	isActive  bool
	createdAt time.Time
	updatedAt time.Time
}

func NewDepartment(
	id string,
	tenantID string,
	name *DepartmentName,
	isActive bool,
	createdAt time.Time,
	updatedAt time.Time,
) (*Department, error) {
	if id == "" || !strings.HasPrefix(id, shareddomain.OrganizationDepartmentIDPrefix) {
		return nil, ErrInvalidDepartmentID
	}

	if tenantID == "" {
		return nil, ErrInvalidTenantID
	}

	if name == nil {
		return nil, ErrDepartmentNameRequired
	}

	return &Department{
		id:        id,
		tenantID:  tenantID,
		name:      name,
		isActive:  isActive,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}, nil
}

func (d *Department) ID() string {
	return d.id
}

func (d *Department) TenantID() string {
	return d.tenantID
}

func (d *Department) Name() *DepartmentName {
	return d.name
}

func (d *Department) IsActive() bool {
	return d.isActive
}

func (d *Department) CreatedAt() time.Time {
	return d.createdAt
}

func (d *Department) UpdatedAt() time.Time {
	return d.updatedAt
}
