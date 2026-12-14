package departmentusecase

import (
	"context"
	"errors"
	"time"

	departmentdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/departments"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
)

type updateDepartmentUseCase struct{ d *deps }

var _ organizationin.UpdateDepartmentUseCase = (*updateDepartmentUseCase)(nil)

func (u *updateDepartmentUseCase) Execute(
	ctx context.Context,
	departmentID string,
	req organizationin.UpdateDepartmentRequest,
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
		if existing.Name().Value() != req.Name {
			other, err := u.d.Departments.GetDepartmentByName(txctx, req.Name)
			switch {
			case err == nil && other != nil && other.ID() != departmentID:
				return organizationout.ErrDepartmentNameAlreadyExists
			case err != nil && !errors.Is(err, organizationout.ErrDepartmentNotFound):
				return err
			}
		}
		name, err := departmentdomain.NewDepartmentName(req.Name)
		if err != nil {
			return err
		}
		result, err = departmentdomain.NewDepartment(
			existing.ID(),
			existing.TenantID(),
			name,
			req.IsActive,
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
