// Package usecase implements the organization application services. It
// depends only on the organization ports and shared domain types: no Gin, sqlx
// or Redis imports are allowed here.
package branchusecase

import (
	"context"
	"errors"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
)

// Dependencies groups the outbound ports the organization use cases require.
type Dependencies struct {
	Branches     organizationout.BranchRepository
	Transactions organizationout.TransactionManager
	IDs          organizationout.IDGenerator
}

type deps struct {
	Dependencies
}

func newDeps(dependencies Dependencies) (*deps, error) {
	if dependencies.Branches == nil {
		return nil, errors.New("organization usecase: branch repository is required")
	}
	if dependencies.Transactions == nil {
		return nil, errors.New("organization usecase: transaction manager is required")
	}
	if dependencies.IDs == nil {
		return nil, errors.New("organization usecase: id generator is required")
	}
	return &deps{Dependencies: dependencies}, nil
}

// New builds every organization branch use case behind the PortIn surface.
func New(dependencies Dependencies) (*organizationin.BranchPortIn, error) {
	d, err := newDeps(dependencies)
	if err != nil {
		return nil, err
	}

	return &organizationin.BranchPortIn{
		CreateBranch:     &createBranchUsecase{d: d},
		GetBranch:        &getBranchUsecase{d: d},
		ListBranches:     &listBranchesUsecase{d: d},
		UpdateBranch:     &updateBranchUsecase{d: d},
		ActivateBranch:   &activateBranchUsecase{d: d},
		DeactivateBranch: &deactivateBranchUsecase{d: d},
	}, nil
}

// tenantIDFromContext returns the tenant attached by the authenticated HTTP
// middleware. Branch rows are tenant scoped, so a request without one must not
// fall back to an unscoped query.
func tenantIDFromContext(ctx context.Context) (string, error) {
	tenantID, ok := tenantctx.FromContext(ctx)
	if !ok {
		return "", organizationout.ErrTenantContextRequired
	}
	return tenantID.String(), nil
}

func branchResponse(branch *branchdomain.Branch) *organizationin.BranchResponse {
	return &organizationin.BranchResponse{
		ID:             branch.ID(),
		TenantID:       branch.TenantID(),
		Name:           branch.Name().Value(),
		City:           branch.City().Value(),
		State:          branch.State().Value(),
		CountryCode:    branch.Country().Code(),
		CountryName:    branch.Country().Name(),
		AddressLine1:   branch.Address().Line1(),
		AddressLine2:   branch.Address().Line2(),
		Latitude:       branch.Location().Latitude(),
		Longitude:      branch.Location().Longitude(),
		GeofenceRadius: branch.Location().GeofenceRadius(),
		GeofenceMode:   branch.GeofenceMode().String(),
		Timezone:       branch.Timezone().Value(),
		IsActive:       branch.IsActive(),
		CreatedAt:      branch.CreatedAt(),
		UpdatedAt:      branch.UpdatedAt(),
	}
}
