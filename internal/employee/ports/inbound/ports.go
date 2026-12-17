package employeein

// InvitationPortIn aggregates the invitation workflow use cases behind one
// injectable surface. HTTP handlers and other inbound adapters depend on this
// struct, never on the concrete use case implementations.
type InvitationPortIn struct {
	InviteEmployee   InviteEmployeeUseCase
	AcceptInvitation AcceptInvitationUseCase
	ResendInvitation ResendInvitationUseCase
	RevokeInvitation RevokeInvitationUseCase
}
