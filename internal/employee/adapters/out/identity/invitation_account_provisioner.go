package identity

import (
	"context"
	"errors"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

type InvitationAccountProvisioner struct {
	provision identityin.ProvisionUserFromInvitationUseCase
}

var _ employeeout.InvitationAccountProvisioner = (*InvitationAccountProvisioner)(nil)

func NewInvitationAccountProvisioner(
	provision identityin.ProvisionUserFromInvitationUseCase,
) (*InvitationAccountProvisioner, error) {
	if provision == nil {
		return nil, customerrors.NewInternalServerError("employee identity adapter: provisioning use case is required")
	}
	return &InvitationAccountProvisioner{provision: provision}, nil
}

func (a *InvitationAccountProvisioner) ProvisionInvitationAccount(
	ctx context.Context,
	input employeeout.ProvisionInvitationAccountInput,
) error {
	if a == nil || a.provision == nil {
		return customerrors.NewInternalServerError("employee identity adapter: provisioning use case is not configured")
	}
	_, err := a.provision.Execute(ctx, identityin.ProvisionUserFromInvitationRequest{
		MembershipID: input.MembershipID,
		TenantID:     input.TenantID,
		Email:        input.Email,
		PhoneNumber:  input.PhoneNumber,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Password:     input.Password,
	})
	if errors.Is(err, identityout.ErrMembershipAlreadyExists) {
		return employeedomain.ErrEmployeeEmailAlreadyExists
	}
	if err != nil {
		return customerrors.WrapInternalServerError("employee identity adapter: provision invited user", err)
	}
	return nil
}
