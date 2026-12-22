package employeein

import "context"

// ─────────────────────────────────────────────────────────────
// Request and response
// ─────────────────────────────────────────────────────────────

// RevokeInvitationRequest is issued by an authenticated tenant administrator
// to cancel an outstanding invitation. The tenant context must be injected by
// the caller from the authenticated session, not from the request body.
type RevokeInvitationRequest struct {
	// TenantID is the tenant that owns the invitation.
	// Set by the HTTP handler from the authenticated session.
	TenantID string
	// InvitedByMembershipID identifies the authenticated manager requesting the revocation.
	InvitedByMembershipID string

	// InvitationID identifies the invitation to revoke.
	InvitationID string
}

// ─────────────────────────────────────────────────────────────
// Use case interface
// ─────────────────────────────────────────────────────────────

// RevokeInvitationUseCase cancels an outstanding invitation. It must only
// operate on non-terminal invitations (pending, delivered, or failed) that
// belong to the caller's tenant. Already accepted, revoked, or expired
// invitations must be rejected.
type RevokeInvitationUseCase interface {
	Execute(ctx context.Context, req RevokeInvitationRequest) error
}
