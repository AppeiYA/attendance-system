package usecase

import (
	"context"
	"errors"
	"time"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type inviteEmployeeUsecase struct {
	d *deps
}

var _ employeein.InviteEmployeeUseCase = (*inviteEmployeeUsecase)(nil)

func (u *inviteEmployeeUsecase) Execute(
	ctx context.Context,
	req employeein.InviteEmployeeRequest,
) (*employeein.InviteEmployeeResponse, error) {
	ctx, tenantID, err := tenantContext(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	if err := u.authorizeInviter(ctx, tenantID, req.InvitedByMembershipID); err != nil {
		return nil, err
	}

	email, err := shareddomain.NewEmail(req.InvitedEmail)
	if err != nil {
		return nil, err
	}
	code, err := employeedomain.NewEmployeeCode(req.EmployeeCode)
	if err != nil {
		return nil, err
	}
	jobTitle, err := employeedomain.NewJobTitle(req.JobTitle)
	if err != nil {
		return nil, err
	}
	employmentType, err := employeedomain.ParseEmploymentType(req.EmploymentType)
	if err != nil {
		return nil, err
	}
	workMode, err := employeedomain.ParseWorkMode(req.WorkMode)
	if err != nil {
		return nil, err
	}

	var employee *employeedomain.Employee
	var invitation *employeedomain.Invitation
	var rawToken string
	var tokenHashValue string

	now := time.Now().UTC()
	expiresAt := now.Add(u.d.cfg.InvitationTTL)

	err = u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		if err := u.d.Invitations.ExpirePendingByEmail(txctx, tenantID, email.Value(), now); err != nil {
			return err
		}
		if err := u.ensureEmailNotAlreadyInvited(txctx, tenantID, email); err != nil {
			return err
		}

		if _, err := u.d.Employees.FindByEmployeeCode(txctx, tenantID, code.Value()); err == nil {
			return employeedomain.ErrEmployeeCodeAlreadyExists
		} else if !errors.Is(err, employeeout.ErrEmployeeNotFound) {
			return err
		}

		if req.ManagerID != "" {
			if _, err := u.d.Employees.FindByID(txctx, tenantID, req.ManagerID); err != nil {
				return err
			}
		}

		employeeID, err := u.d.IDs.GenerateID(shareddomain.EmployeeIDPrefix)
		if err != nil {
			return err
		}
		invitationID, err := u.d.IDs.GenerateID(shareddomain.EmployeeInvitationIDPrefix)
		if err != nil {
			return err
		}
		membershipID, err := u.d.IDs.GenerateID(shareddomain.MembershipIDPrefix)
		if err != nil {
			return err
		}

		employee, err = employeedomain.NewEmployee(
			employeeID,
			tenantID,
			membershipID,
			req.BranchID,
			req.DepartmentID,
			req.ManagerID,
			code,
			jobTitle,
			employmentType,
			req.EmploymentStartDate,
			workMode,
			employeedomain.EmployeeStatusInvited,
		)
		if err != nil {
			return err
		}

		rawToken, err = u.d.Tokens.Generate()
		if err != nil {
			return err
		}
		tokenHash, err := employeedomain.NewInvitationTokenHash(u.d.TokenHasher.Hash(rawToken))
		if err != nil {
			return err
		}
		tokenHashValue = tokenHash.Value()
		invitation, err = employeedomain.NewInvitation(
			invitationID,
			tenantID,
			membershipID,
			req.InvitedByMembershipID,
			email,
			tokenHash,
			expiresAt,
		)
		if err != nil {
			return err
		}

		if err := u.d.Invitations.Save(txctx, invitation); err != nil {
			return err
		}
		return u.d.Employees.Save(txctx, employee)
	})
	if err != nil {
		return nil, err
	}

	if err := u.d.Sender.SendInvitation(
		ctx,
		invitation.ID(),
		invitation.TenantID(),
		email.Value(),
		rawToken,
		tokenHashValue,
		invitation.ExpiresAt(),
	); err != nil {
		u.d.markInvitationFailedBestEffort(ctx, invitation, invitation.ID())
		return nil, err
	}

	return &employeein.InviteEmployeeResponse{
		InvitationID: invitation.ID(),
		InvitedEmail: email.Value(),
		EmployeeID:   employee.ID(),
		ExpiresAt:    invitation.ExpiresAt(),
	}, nil
}

// ensureEmailNotAlreadyInvited rejects an invitation when an employee with the
// same email already exists in tenantID, whether their invitation is still
// outstanding or has already been accepted.
func (u *inviteEmployeeUsecase) ensureEmailNotAlreadyInvited(
	ctx context.Context,
	tenantID string,
	email *shareddomain.Email,
) error {
	_, err := u.d.Employees.FindByEmail(ctx, tenantID, email.Value())
	switch {
	case err == nil:
		return employeedomain.ErrEmployeeEmailAlreadyExists
	case errors.Is(err, employeeout.ErrEmployeeNotFound):
		return nil
	default:
		return err
	}
}

func (u *inviteEmployeeUsecase) authorizeInviter(
	ctx context.Context,
	tenantID,
	membershipID string,
) error {
	if membershipID == "" {
		return employeeout.ErrInviterNotAuthorized
	}
	membership, err := u.d.Memberships.FindMembershipByID(ctx, membershipID)
	if err != nil {
		if errors.Is(err, identityout.ErrMembershipNotFound) {
			return employeeout.ErrInviterNotAuthorized
		}
		return err
	}
	if membership == nil || !membership.IsActive() {
		return identitydomain.ErrMembershipInactive
	}
	if membership.TenantID().String() != tenantID {
		return identitydomain.ErrNotAMember
	}
	if !membership.Role().CanManage() {
		return employeeout.ErrInviterNotAuthorized
	}

	inviter, err := u.d.Identity.FindUserByID(ctx, membership.UserID())
	if err != nil {
		if errors.Is(err, identityout.ErrUserNotFound) {
			return employeeout.ErrInviterNotAuthorized
		}
		return err
	}
	if inviter == nil || !inviter.IsActive() {
		return employeeout.ErrInviterNotAuthorized
	}
	return nil
}
