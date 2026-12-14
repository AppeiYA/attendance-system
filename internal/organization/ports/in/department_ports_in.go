package organizationin

import (
	"context"
	"time"
)

type CreateDepartmentRequest struct {
	Name string
}

type UpdateDepartmentRequest struct {
	Name     string
	IsActive bool
}

type DepartmentResponse struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

const (
	ListDepartmentsDefaultLimit = 100
	ListDepartmentsMaxLimit     = 100
)

type ListDepartmentsRequest struct {
	Limit  int
	Offset int
}

func (r ListDepartmentsRequest) Page() (limit, offset int) {
	limit = r.Limit
	if limit <= 0 {
		limit = ListDepartmentsDefaultLimit
	}
	if limit > ListDepartmentsMaxLimit {
		limit = ListDepartmentsMaxLimit
	}
	offset = r.Offset
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

type ListDepartmentsResponse struct {
	Departments []DepartmentResponse `json:"departments"`
	Total       int                  `json:"total"`
}

type CreateDepartmentUseCase interface {
	Execute(ctx context.Context, req CreateDepartmentRequest) (*DepartmentResponse, error)
}

type GetDepartmentUseCase interface {
	Execute(ctx context.Context, departmentID string) (*DepartmentResponse, error)
}

type ListDepartmentsUseCase interface {
	Execute(ctx context.Context, req ListDepartmentsRequest) (*ListDepartmentsResponse, error)
}

type UpdateDepartmentUseCase interface {
	Execute(ctx context.Context, departmentID string, req UpdateDepartmentRequest) (*DepartmentResponse, error)
}

type ActivateDepartmentUseCase interface {
	Execute(ctx context.Context, departmentID string) (*DepartmentResponse, error)
}

type DeactivateDepartmentUseCase interface {
	Execute(ctx context.Context, departmentID string) (*DepartmentResponse, error)
}

type DepartmentPortIn struct {
	CreateDepartment     CreateDepartmentUseCase
	GetDepartment        GetDepartmentUseCase
	ListDepartments      ListDepartmentsUseCase
	UpdateDepartment     UpdateDepartmentUseCase
	ActivateDepartment   ActivateDepartmentUseCase
	DeactivateDepartment DeactivateDepartmentUseCase
}
