package employeeout

import (
	"context"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
)

// MembershipReader fetches tenant membership information from the identity
// boundary. Use cases call this to verify that a user belongs to a tenant and
// to retrieve their role before creating or updating an employee record.
type MembershipReader interface {
	// FindMembershipByID returns the membership with the given ID, or an error
	// if no matching membership exists.
	FindMembershipByID(ctx context.Context, membershipID string) (*identitydomain.Membership, error)
}
