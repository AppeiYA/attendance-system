package departmentusecase

import (
	"context"
	"time"

	departmentdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/departments"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
)

type setDepartmentActiveUseCase struct {
	d      *deps
	active bool
}

var (
	_ organizationin.ActivateDepartmentUseCase   = (*setDepartmentActiveUseCase)(nil)
	_ organizationin.DeactivateDepartmentUseCase = (*setDepartmentActiveUseCase)(nil)
)

func (u *setDepartmentActiveUseCase) Execute(
	ctx context.Context,
	departmentID string,
) (*organizationin.DepartmentResponse, error) {
	if departmentID == "" {
		return nil, organizationout.ErrDepartmentNotFound
	}
	var result *departmentdomain.Department
	err := u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		existing, err := u.d.Departments.GetDepartmentByID(txctx, departmentID)
		if err != nil {
			return err
		}
		if existing.IsActive() == u.active {
			result = existing
			return nil
		}
		result, err = departmentdomain.NewDepartment(
			existing.ID(),
			existing.TenantID(),
			existing.Name(),
			u.active,
			existing.CreatedAt(),
			time.Now().UTC(),
		)
		if err != nil {
			return err
		}
		return u.d.Departments.UpdateDepartment(txctx, result)
	})
	if err != nil {
		return nil, err
	}
	return departmentResponse(result), nil
}
