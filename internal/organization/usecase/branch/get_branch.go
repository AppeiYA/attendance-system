package branchusecase

import (
	"context"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
)

type getBranchUsecase struct {
	d *deps
}

var _ organizationin.GetBranchUseCase = (*getBranchUsecase)(nil)

func (u *getBranchUsecase) Execute(
	ctx context.Context,
	branchID string,
) (*organizationin.BranchResponse, error) {
	if branchID == "" {
		return nil, organizationout.ErrBranchNotFound
	}

	var branch *branchdomain.Branch
	err := u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		var err error
		branch, err = u.d.Branches.GetBranchByID(txctx, branchID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return branchResponse(branch), nil
}
