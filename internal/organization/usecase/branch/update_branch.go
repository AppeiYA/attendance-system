package branchusecase

import (
	"context"
	"errors"
	"time"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
)

type updateBranchUsecase struct {
	d *deps
}

var _ organizationin.UpdateBranchUseCase = (*updateBranchUsecase)(nil)

func (u *updateBranchUsecase) Execute(
	ctx context.Context,
	branchID string,
	req organizationin.UpdateBranchRequest,
) (*organizationin.BranchResponse, error) {
	if branchID == "" {
		return nil, organizationout.ErrBranchNotFound
	}

	var updated *branchdomain.Branch
	err := u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		existing, err := u.d.Branches.GetBranchByID(txctx, branchID)
		if err != nil {
			return err
		}

		if existing.Name().Value() != req.Name {
			other, err := u.d.Branches.GetBranchByName(txctx, req.Name)
			switch {
			case err == nil && other != nil && other.ID() != branchID:
				return organizationout.ErrBranchNameAlreadyExists
			case err != nil && !errors.Is(err, organizationout.ErrBranchNotFound):
				return err
			}
		}

		geofenceMode := existing.GeofenceMode().String()
		if req.GeofenceMode != "" {
			geofenceMode = req.GeofenceMode
		}

		updated, err = branchdomain.ReconstituteBranch(
			existing.ID(),
			existing.TenantID(),
			req.Name,
			req.City,
			req.State,
			req.CountryCode,
			req.AddressLine1,
			req.AddressLine2,
			req.Latitude,
			req.Longitude,
			req.GeofenceRadius,
			geofenceMode,
			req.Timezone,
			req.IsActive,
			existing.CreatedAt(),
			time.Now().UTC(),
		)
		if err != nil {
			return err
		}

		return u.d.Branches.UpdateBranch(txctx, updated)
	})
	if err != nil {
		return nil, err
	}

	return branchResponse(updated), nil
}
