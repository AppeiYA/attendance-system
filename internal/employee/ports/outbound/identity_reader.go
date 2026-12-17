package employeeout

import (
	"context"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
)

// IdentityReader fetches global user information from the identity boundary.
// Use cases call this when they need to look up the email address or profile
// associated with a user ID before creating an invitation.
type IdentityReader interface {
	// FindUserByID returns the user with the given ID, or an error if no
	// matching user exists.
	FindUserByID(ctx context.Context, userID string) (*identitydomain.User, error)
}
