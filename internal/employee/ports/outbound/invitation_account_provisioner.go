package employeeout

import "context"

// ProvisionInvitationAccountInput carries the invitee's identity details that
// are activated when an invitation is accepted. The membership ID was reserved
// when the employee record was created so the employee and identity records
// stay linked by the same identifier.
type ProvisionInvitationAccountInput struct {
	MembershipID string
	TenantID     string
	Email        string
	PhoneNumber  string
	FirstName    string
	LastName     string
	// Password is cleartext only across the in-process port; identity validates
	// and hashes it. Implementations and callers must never log this value.
	Password string
}

// InvitationAccountProvisioner asks the identity module to provision the
// invitee's user and tenant membership. The adapter translates this DTO to the
// identity module's inbound request.
type InvitationAccountProvisioner interface {
	ProvisionInvitationAccount(ctx context.Context, input ProvisionInvitationAccountInput) error
}
