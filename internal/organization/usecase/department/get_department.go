package departmentusecase

import (
	"context"

	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
)

type getDepartmentUseCase struct{ d *deps }

var _ organizationin.GetDepartmentUseCase = (*getDepartmentUseCase)(nil)

func (u *getDepartmentUseCase) Execute(
	ctx context.Context,
	departmentID string,
) (*organizationin.DepartmentResponse, error) {
	if departmentID == "" {
		return nil, organizationout.ErrDepartmentNotFound
	}
	var result *organizationin.DepartmentResponse
	err := u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		department, err := u.d.Departments.GetDepartmentByID(txctx, departmentID)
		if err != nil {
			return err
		}
		result = departmentResponse(department)
		return nil
	})
	return result, err
}
