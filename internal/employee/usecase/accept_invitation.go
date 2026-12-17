package usecase

import (
	"context"
	"errors"
	"time"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type acceptInvitationUsecase struct {
	d *deps
}

var _ employeein.AcceptInvitationUseCase = (*acceptInvitationUsecase)(nil)

func (u *acceptInvitationUsecase) Execute(
	ctx context.Context,
	req employeein.AcceptInvitationRequest,
) (*employeein.AcceptInvitationResponse, error) {
	if req.Token == "" {
		return nil, employeeout.ErrInvitationTokenNotFound
	}
	password, err := identitydomain.NewPassword(req.Password)
	if err != nil {
		return nil, err
	}
	phoneNumber, err := shareddomain.NewOptionalPhoneNumber(req.PhoneNumber)
	if err != nil {
		return nil, err
	}
	if u.d.Accounts != nil && u.d.Hasher == nil {
		return nil, employeeout.ErrAccountProvisioningNotConfigured
	}

	var passwordHash string
	if u.d.Accounts != nil {
		passwordHash, err = u.d.Hasher.HashPassword(password.Value())
		if err != nil {
			return nil, err
		}
	}

	tokenHashValue := u.d.TokenHasher.Hash(req.Token)
	candidateHash, err := employeedomain.NewInvitationTokenHash(tokenHashValue)
	if err != nil {
		return nil, employeeout.ErrInvitationTokenNotFound
	}
	found, err := u.d.Invitations.FindByTokenHash(ctx, tokenHashValue)
	if err != nil {
		if errors.Is(err, employeeout.ErrInvitationNotFound) {
			return nil, employeeout.ErrInvitationTokenNotFound
		}
		return nil, err
	}
	if found == nil || !found.MatchesTokenHash(candidateHash) {
		return nil, employeeout.ErrInvitationTokenNotFound
	}

	ctx, tenantID, err := tenantContext(ctx, found.TenantID())
	if err != nil {
		return nil, err
	}

	var invitation *employeedomain.Invitation
	var employee *employeedomain.Employee
	var expired bool

	now := time.Now().UTC()
	err = u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		current, err := u.d.Invitations.FindByID(txctx, tenantID, found.ID())
		if err != nil {
			return err
		}
		invitation = current

		if invitation.Status() == employeedomain.InvitationStatusExpired {
			expired = true
			return nil
		}
		if invitation.IsExpired(now) && !invitation.Status().IsTerminal() {
			if err := invitation.Expire(now); err != nil {
				return err
			}
			if err := u.d.Invitations.Update(txctx, invitation); err != nil {
				return err
			}
			expired = true
			return nil
		}

		employee, err = u.d.Employees.FindByMembershipID(txctx, tenantID, invitation.MembershipID())
		if err != nil {
			return err
		}
		if err := employee.Activate(); err != nil {
			return err
		}

		if u.d.Accounts != nil {
			phone := ""
			if phoneNumber != nil {
				phone = phoneNumber.Value()
			}
			if err := u.d.Accounts.ProvisionInvitationAccount(txctx, employeeout.ProvisionInvitationAccountInput{
				InvitationID: invitation.ID(),
				EmployeeID:   employee.ID(),
				MembershipID: invitation.MembershipID(),
				TenantID:     tenantID,
				Email:        invitation.InvitedEmail().Value(),
				PhoneNumber:  phone,
				PasswordHash: passwordHash,
			}); err != nil {
				return err
			}
		}

		if err := invitation.Accept(now); err != nil {
			return err
		}
		if err := u.d.Employees.Update(txctx, employee); err != nil {
			return err
		}
		return u.d.Invitations.Update(txctx, invitation)
	})
	if err != nil {
		return nil, err
	}
	if expired {
		return nil, employeedomain.ErrInvitationExpired
	}

	return &employeein.AcceptInvitationResponse{
		EmployeeID:   employee.ID(),
		MembershipID: invitation.MembershipID(),
	}, nil
}
