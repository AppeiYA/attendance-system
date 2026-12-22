package departmentusecase

import (
	"context"
	"errors"
	"time"

	departmentdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/departments"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type createDepartmentUseCase struct{ d *deps }

var _ organizationin.CreateDepartmentUseCase = (*createDepartmentUseCase)(nil)

func (u *createDepartmentUseCase) Execute(
	ctx context.Context,
	req organizationin.CreateDepartmentRequest,
) (*organizationin.DepartmentResponse, error) {
	tenantID, err := tenantIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var department *departmentdomain.Department
	err = u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		_, err := u.d.Departments.GetDepartmentByName(txctx, req.Name)
		switch {
		case err == nil:
			return organizationout.ErrDepartmentNameAlreadyExists
		case !errors.Is(err, organizationout.ErrDepartmentNotFound):
			return err
		}

		id, err := u.d.IDs.GenerateID(shareddomain.OrganizationDepartmentIDPrefix)
		if err != nil {
			return err
		}
		name, err := departmentdomain.NewDepartmentName(req.Name)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		department, err = departmentdomain.NewDepartment(id, tenantID, name, true, now, now)
		if err != nil {
			return err
		}
		return u.d.Departments.SaveDepartment(txctx, department)
	})
	if err != nil {
		return nil, err
	}
	return departmentResponse(department), nil
}
