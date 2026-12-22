package organizationout

import (
	"context"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
)

// BranchRepository persists branches. Implementations run inside the ambient
// tenant-scoped transaction, so the tenant is never passed as an argument.
type BranchRepository interface {
	SaveBranch(ctx context.Context, branch *branchdomain.Branch) error
	GetBranchByID(ctx context.Context, id string) (*branchdomain.Branch, error)
	GetBranchByName(ctx context.Context, name string) (*branchdomain.Branch, error)
	// ListBranches returns one page of branches. Callers pass an already
	// normalized limit/offset and use CountBranches for the total.
	ListBranches(ctx context.Context, limit, offset int) ([]*branchdomain.Branch, error)
	CountBranches(ctx context.Context) (int, error)
	UpdateBranch(ctx context.Context, branch *branchdomain.Branch) error
}
