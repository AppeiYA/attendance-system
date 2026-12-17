package employeeout

import (
	"context"
	"time"
)

// InvitationSender delivers an employee invitation to the invited address.
// Implementations may send directly or enqueue for asynchronous delivery.
type InvitationSender interface {
	// SendInvitation delivers the invitation link to the given email address.
	// token is the raw (unhashed) token to embed in the action URL.
	// expiresAt is the moment at which the invitation ceases to be valid.
	SendInvitation(ctx context.Context, to, token string, expiresAt time.Time) error
}
