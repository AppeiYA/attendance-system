package branchusecase

import (
	"context"
	"time"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
)

type activateBranchUsecase struct {
	d *deps
}

var _ organizationin.ActivateBranchUseCase = (*activateBranchUsecase)(nil)

func (u *activateBranchUsecase) Execute(
	ctx context.Context,
	branchID string,
) (*organizationin.BranchResponse, error) {
	return u.d.setBranchActive(ctx, branchID, true)
}

type deactivateBranchUsecase struct {
	d *deps
}

var _ organizationin.DeactivateBranchUseCase = (*deactivateBranchUsecase)(nil)

func (u *deactivateBranchUsecase) Execute(
	ctx context.Context,
	branchID string,
) (*organizationin.BranchResponse, error) {
	return u.d.setBranchActive(ctx, branchID, false)
}

func (d *deps) setBranchActive(
	ctx context.Context,
	branchID string,
	active bool,
) (*organizationin.BranchResponse, error) {
	if branchID == "" {
		return nil, organizationout.ErrBranchNotFound
	}

	var result *branchdomain.Branch
	err := d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		existing, err := d.Branches.GetBranchByID(txctx, branchID)
		if err != nil {
			return err
		}

		if existing.IsActive() == active {
			result = existing
			return nil
		}

		result, err = branchdomain.ReconstituteBranch(
			existing.ID(),
			existing.TenantID(),
			existing.Name().Value(),
			existing.City().Value(),
			existing.State().Value(),
			existing.Country().Code(),
			existing.Address().Line1(),
			existing.Address().Line2(),
			existing.Location().Latitude(),
			existing.Location().Longitude(),
			existing.Location().GeofenceRadius(),
			existing.GeofenceMode().String(),
			existing.Timezone().Value(),
			active,
			existing.CreatedAt(),
			time.Now().UTC(),
		)
		if err != nil {
			return err
		}

		return d.Branches.UpdateBranch(txctx, result)
	})
	if err != nil {
		return nil, err
	}

	return branchResponse(result), nil
}
