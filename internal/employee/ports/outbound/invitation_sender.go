package employeeout

import (
	"context"
	"time"
)

// InvitationSender delivers an employee invitation to the invited address.
// Implementations may send directly or enqueue for asynchronous delivery.
type InvitationSender interface {
	// SendInvitation queues the invitation link for the given invitation.
	// token is the raw (unhashed) token to embed in the action URL; tokenHash
	// identifies this issuance so stale delivery retries can be ignored.
	SendInvitation(
		ctx context.Context,
		invitationID, tenantID, to, token, tokenHash string,
		expiresAt time.Time,
	) error
}
