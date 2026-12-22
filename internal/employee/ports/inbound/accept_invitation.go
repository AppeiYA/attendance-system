package employeein

import "context"

// ─────────────────────────────────────────────────────────────
// Request and response
// ─────────────────────────────────────────────────────────────

// AcceptInvitationRequest carries the data supplied by the invitee.
// The token comes from the invitation link; the remaining fields are the
// invitee's own account details. Administrator-controlled employee fields
// (branch, department, manager, employment type, etc.) are intentionally
// absent — the invitee has no authority to set those.
type AcceptInvitationRequest struct {
	// Token is the raw (unhashed) invitation token extracted from the
	// acceptance link. The use case hashes it before comparing against storage.
	Token string

	// PhoneNumber is the invitee's optional phone number in E.164 format.
	// An empty string means the invitee chose not to supply one.
	PhoneNumber string

	// FirstName and LastName are the invitee's profile names.
	FirstName string
	LastName  string

	// Password is the plaintext password chosen by the invitee.
	// The use case hashes it before persisting.
	Password string
}

// AcceptInvitationResponse confirms the successful acceptance and provides
// the new employee's identity so the caller can redirect or display it.
type AcceptInvitationResponse struct {
	EmployeeID   string
	MembershipID string
}

// ─────────────────────────────────────────────────────────────
// Use case interface
// ─────────────────────────────────────────────────────────────

// AcceptInvitationUseCase completes the employee onboarding workflow. It
// verifies the token, activates the employee record, and sets the invitee's
// credentials. It must reject tokens that are expired, already accepted, or
// revoked.
type AcceptInvitationUseCase interface {
	Execute(ctx context.Context, req AcceptInvitationRequest) (*AcceptInvitationResponse, error)
}
