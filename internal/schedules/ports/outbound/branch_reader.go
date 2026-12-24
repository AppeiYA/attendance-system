package schedulesout

import "context"

// BranchReader fetches the minimal branch information needed by the scheduling
// domain from the Organization boundary.
//
// The scheduling domain must not import the organization domain package. This
// narrow interface carries only what scheduling use cases actually need:
// confirmation that a branch exists and belongs to the same tenant.
type BranchReader interface {
	// BranchExistsInTenant reports whether a branch with the given branchID
	// belongs to tenantID. It returns ErrBranchNotFound when the branch does
	// not exist within that tenant.
	BranchExistsInTenant(ctx context.Context, tenantID, branchID string) error
}
