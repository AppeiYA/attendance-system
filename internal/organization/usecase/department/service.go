// Package departmentusecase implements the organization department services.
package departmentusecase

import (
	"context"
	"errors"

	departmentdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/departments"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
)

type Dependencies struct {
	Departments  organizationout.DepartmentRepository
	Transactions organizationout.TransactionManager
	IDs          organizationout.IDGenerator
}

type deps struct {
	Dependencies
}

func New(dependencies Dependencies) (*organizationin.DepartmentPortIn, error) {
	if dependencies.Departments == nil {
		return nil, errors.New("organization department usecase: department repository is required")
	}
	if dependencies.Transactions == nil {
		return nil, errors.New("organization department usecase: transaction manager is required")
	}
	if dependencies.IDs == nil {
		return nil, errors.New("organization department usecase: id generator is required")
	}
	d := &deps{Dependencies: dependencies}
	return &organizationin.DepartmentPortIn{
		CreateDepartment:     &createDepartmentUseCase{d: d},
		GetDepartment:        &getDepartmentUseCase{d: d},
		ListDepartments:      &listDepartmentsUseCase{d: d},
		UpdateDepartment:     &updateDepartmentUseCase{d: d},
		ActivateDepartment:   &setDepartmentActiveUseCase{d: d, active: true},
		DeactivateDepartment: &setDepartmentActiveUseCase{d: d, active: false},
	}, nil
}

func tenantIDFromContext(ctx context.Context) (string, error) {
	tenantID, ok := tenantctx.FromContext(ctx)
	if !ok {
		return "", organizationout.ErrTenantContextRequired
	}
	return tenantID.String(), nil
}

func departmentResponse(department *departmentdomain.Department) *organizationin.DepartmentResponse {
	return &organizationin.DepartmentResponse{
		ID:        department.ID(),
		TenantID:  department.TenantID(),
		Name:      department.Name().Value(),
		IsActive:  department.IsActive(),
		CreatedAt: department.CreatedAt(),
		UpdatedAt: department.UpdatedAt(),
	}
}
