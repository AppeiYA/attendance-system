package identity

import (
	"context"
	"errors"
	"testing"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
)

func TestInvitationAccountProvisionerMapsEmployeeDTOToIdentityRequest(t *testing.T) {
	provision := &stubProvisionUserFromInvitation{}
	adapter, err := NewInvitationAccountProvisioner(provision)
	if err != nil {
		t.Fatalf("NewInvitationAccountProvisioner: %v", err)
	}

	input := employeeout.ProvisionInvitationAccountInput{
		MembershipID: "mem-1",
		TenantID:     "tenant-1",
		Email:        "person@example.com",
		PhoneNumber:  "+14155552671",
		FirstName:    "First",
		LastName:     "Last",
		Password:     "Str0ng!Passw0rd",
	}
	if err := adapter.ProvisionInvitationAccount(context.Background(), input); err != nil {
		t.Fatalf("ProvisionInvitationAccount: %v", err)
	}
	if provision.request != (identityin.ProvisionUserFromInvitationRequest{
		MembershipID: input.MembershipID,
		TenantID:     input.TenantID,
		Email:        input.Email,
		PhoneNumber:  input.PhoneNumber,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Password:     input.Password,
	}) {
		t.Fatalf("identity request = %+v, want mapped employee DTO", provision.request)
	}
}

func TestInvitationAccountProvisionerMapsExistingMembershipError(t *testing.T) {
	adapter, err := NewInvitationAccountProvisioner(&stubProvisionUserFromInvitation{
		err: identityout.ErrMembershipAlreadyExists,
	})
	if err != nil {
		t.Fatalf("NewInvitationAccountProvisioner: %v", err)
	}
	err = adapter.ProvisionInvitationAccount(context.Background(), employeeout.ProvisionInvitationAccountInput{})
	if !errors.Is(err, employeedomain.ErrEmployeeEmailAlreadyExists) {
		t.Fatalf("ProvisionInvitationAccount error = %v, want employee duplicate error", err)
	}
}

type stubProvisionUserFromInvitation struct {
	request identityin.ProvisionUserFromInvitationRequest
	err     error
}

var _ identityin.ProvisionUserFromInvitationUseCase = (*stubProvisionUserFromInvitation)(nil)

func (s *stubProvisionUserFromInvitation) Execute(
	_ context.Context,
	request identityin.ProvisionUserFromInvitationRequest,
) (*identityin.ProvisionUserFromInvitationResponse, error) {
	s.request = request
	return nil, s.err
}
