package employeein

import (
	"context"
	"time"
)

// ─────────────────────────────────────────────────────────────
// Request and response
// ─────────────────────────────────────────────────────────────

// ResendInvitationRequest is issued by an authenticated tenant administrator
// to retry delivery of an existing invitation. The tenant and administrator
// context must be injected by the caller from the authenticated session, not
// from the request body.
type ResendInvitationRequest struct {
	// TenantID is the tenant that owns the invitation.
	// Set by the HTTP handler from the authenticated session.
	TenantID string

	// InvitationID identifies the invitation to resend.
	InvitationID string
}

// ResendInvitationResponse confirms that a new token has been issued and the
// invitation re-queued for delivery.
type ResendInvitationResponse struct {
	InvitationID string
	InvitedEmail string
	ExpiresAt    time.Time
}

// ─────────────────────────────────────────────────────────────
// Use case interface
// ─────────────────────────────────────────────────────────────

// ResendInvitationUseCase re-issues the invitation token and re-queues the
// invitation email. It must only operate on invitations that are still
// actionable (pending, delivered, or failed) and belong to the caller's
// tenant. Accepted, revoked, and expired invitations must be rejected.
type ResendInvitationUseCase interface {
	Execute(ctx context.Context, req ResendInvitationRequest) (*ResendInvitationResponse, error)
}
