package branchusecase

import (
	"context"
	"errors"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type createBranchUsecase struct {
	d *deps
}

var _ organizationin.CreateBranchUseCase = (*createBranchUsecase)(nil)

func (u *createBranchUsecase) Execute(
	ctx context.Context,
	req organizationin.CreateBranchRequest,
) (*organizationin.BranchResponse, error) {
	tenantID, err := tenantIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var branch *branchdomain.Branch
	err = u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		_, err := u.d.Branches.GetBranchByName(txctx, req.Name)
		switch {
		case err == nil:
			return organizationout.ErrBranchNameAlreadyExists
		case !errors.Is(err, organizationout.ErrBranchNotFound):
			return err
		}

		branchID, err := u.d.IDs.GenerateID(shareddomain.OrganizationBranchIDPrefix)
		if err != nil {
			return err
		}

		city, err := branchdomain.NewBranchCity(req.City)
		if err != nil {
			return err
		}
		state, err := branchdomain.NewBranchState(req.State)
		if err != nil {
			return err
		}
		country, err := shareddomain.NewCountry(req.CountryCode)
		if err != nil {
			return err
		}
		address, err := branchdomain.NewBranchAddress(req.AddressLine1, req.AddressLine2)
		if err != nil {
			return err
		}
		location, err := shareddomain.NewLocation(
			req.Latitude,
			req.Longitude,
			req.GeofenceRadius,
		)
		if err != nil {
			return err
		}
		geofenceMode := branchdomain.GeofenceModeStrict
		if req.GeofenceMode != "" {
			geofenceMode, err = branchdomain.ParseGeofenceMode(req.GeofenceMode)
			if err != nil {
				return err
			}
		}
		timezone, err := shareddomain.NewTimezone(req.Timezone)
		if err != nil {
			return err
		}

		branch, err = branchdomain.NewBranch(
			branchID,
			tenantID,
			req.Name,
			city,
			state,
			country,
			address,
			location,
			geofenceMode,
			timezone,
			true,
		)
		if err != nil {
			return err
		}

		return u.d.Branches.SaveBranch(txctx, branch)
	})
	if err != nil {
		return nil, err
	}

	return branchResponse(branch), nil
}
