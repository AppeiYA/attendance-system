package departmentusecase

import (
	"context"

	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
)

type listDepartmentsUseCase struct{ d *deps }

var _ organizationin.ListDepartmentsUseCase = (*listDepartmentsUseCase)(nil)

func (u *listDepartmentsUseCase) Execute(
	ctx context.Context,
	req organizationin.ListDepartmentsRequest,
) (*organizationin.ListDepartmentsResponse, error) {
	limit, offset := req.Page()
	result := &organizationin.ListDepartmentsResponse{
		Departments: make([]organizationin.DepartmentResponse, 0),
	}
	err := u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		total, err := u.d.Departments.CountDepartments(txctx)
		if err != nil {
			return err
		}
		departments, err := u.d.Departments.ListDepartments(txctx, limit, offset)
		if err != nil {
			return err
		}
		result.Total = total
		for _, department := range departments {
			if department != nil {
				result.Departments = append(result.Departments, *departmentResponse(department))
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
