package employeeout

import "context"

// ProvisionInvitationAccountInput carries the invitee's identity details that
// are activated when an invitation is accepted. The membership ID was reserved
// when the employee record was created so the employee and identity records
// stay linked by the same identifier.
type ProvisionInvitationAccountInput struct {
	InvitationID string
	EmployeeID   string
	MembershipID string
	TenantID     string
	Email        string
	PhoneNumber  string
	PasswordHash string
}

// InvitationAccountProvisioner creates or activates the invitee's identity
// user and tenant membership. Implementations live at the identity boundary.
type InvitationAccountProvisioner interface {
	ProvisionInvitationAccount(ctx context.Context, input ProvisionInvitationAccountInput) error
}
