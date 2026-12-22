package branchusecase

import (
	"context"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
)

type listBranchesUsecase struct {
	d *deps
}

var _ organizationin.ListBranchesUseCase = (*listBranchesUsecase)(nil)

func (u *listBranchesUsecase) Execute(
	ctx context.Context,
	req organizationin.ListBranchesRequest,
) (*organizationin.ListBranchesResponse, error) {
	limit, offset := req.Page()

	var branches []*branchdomain.Branch
	var total int
	err := u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		var err error
		total, err = u.d.Branches.CountBranches(txctx)
		if err != nil {
			return err
		}
		branches, err = u.d.Branches.ListBranches(txctx, limit, offset)
		return err
	})
	if err != nil {
		return nil, err
	}

	response := make([]organizationin.BranchResponse, 0, len(branches))
	for _, branch := range branches {
		if branch == nil {
			continue
		}
		response = append(response, *branchResponse(branch))
	}
	return &organizationin.ListBranchesResponse{Branches: response, Total: total}, nil
}
