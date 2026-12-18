package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

type provisionUserFromInvitationUsecase struct {
	d *deps
}

var _ identityin.ProvisionUserFromInvitationUseCase = (*provisionUserFromInvitationUsecase)(nil)

func (u *provisionUserFromInvitationUsecase) Execute(
	ctx context.Context,
	req identityin.ProvisionUserFromInvitationRequest,
) (*identityin.ProvisionUserFromInvitationResponse, error) {
	if u == nil || u.d == nil {
		return nil, customerrors.NewInternalServerError("identity invitation provisioning: use case is not configured")
	}
	if u.d.Users == nil || u.d.Tenants == nil || u.d.IDs == nil || u.d.Hasher == nil || u.d.Transactions == nil {
		return nil, customerrors.NewInternalServerError("identity invitation provisioning: required dependencies are not configured")
	}

	email, err := shareddomain.NewEmail(req.Email)
	if err != nil {
		return nil, err
	}
	password, err := identitydomain.NewPassword(req.Password)
	if err != nil {
		return nil, err
	}
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil || tenantID == uuid.Nil {
		return nil, identitydomain.ErrInvalidTenantID
	}
	if req.MembershipID == "" {
		return nil, identitydomain.ErrInvalidMembershipID
	}

	var result identityin.ProvisionUserFromInvitationResponse
	err = u.d.Transactions.WithinGlobalTransaction(ctx, func(txctx context.Context) error {
		user, err := u.d.Users.GetUserByEmail(txctx, email.Value())
		createdUser := false
		switch {
		case errors.Is(err, identityout.ErrUserNotFound):
			user, err = u.createInvitedUser(txctx, req, email, password)
			if err != nil {
				return err
			}
			createdUser = true
		case err != nil:
			return err
		default:
			if !user.IsActive() {
				return identityout.ErrInactiveAccount
			}
		}

		if _, err := u.d.Tenants.GetMembership(txctx, user.ID(), tenantID); err == nil {
			return identityout.ErrMembershipAlreadyExists
		} else if !errors.Is(err, identityout.ErrMembershipNotFound) {
			return err
		}
		if !createdUser && !user.IsEmailVerified() {
			user.VerifyEmail()
			if err := u.d.Users.UpdateUser(txctx, user); err != nil {
				return customerrors.WrapInternalServerError("identity invitation provisioning: verify existing user email", err)
			}
		}

		membership, err := identitydomain.NewMembership(
			req.MembershipID,
			user.ID(),
			tenantID,
			identitydomain.RoleMember,
		)
		if err != nil {
			return err
		}
		if err := u.d.Tenants.SaveMembership(txctx, membership); err != nil {
			return err
		}

		result = identityin.ProvisionUserFromInvitationResponse{
			UserID:       user.ID(),
			MembershipID: membership.ID(),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (u *provisionUserFromInvitationUsecase) createInvitedUser(
	ctx context.Context,
	req identityin.ProvisionUserFromInvitationRequest,
	email *shareddomain.Email,
	password *identitydomain.Password,
) (*identitydomain.User, error) {
	firstName, err := identitydomain.NewUsername(req.FirstName, identitydomain.FirstName)
	if err != nil {
		return nil, err
	}
	lastName, err := identitydomain.NewUsername(req.LastName, identitydomain.LastName)
	if err != nil {
		return nil, err
	}
	phoneNumber, err := shareddomain.NewOptionalPhoneNumber(req.PhoneNumber)
	if err != nil {
		return nil, err
	}
	passwordHash, err := u.d.Hasher.HashPassword(password.Value())
	if err != nil {
		return nil, err
	}
	passwordHashObject, err := identitydomain.NewPasswordHash(passwordHash)
	if err != nil {
		return nil, err
	}
	userID, err := u.d.IDs.GenerateID(shareddomain.UserIDPrefix)
	if err != nil {
		return nil, err
	}
	user, err := identitydomain.NewUser(userID, email, firstName, lastName, phoneNumber, passwordHashObject)
	if err != nil {
		return nil, err
	}
	user.VerifyEmail()
	if err := u.d.Users.SaveUser(ctx, user); err != nil {
		return nil, customerrors.WrapInternalServerError("identity invitation provisioning: save invited user", err)
	}
	return user, nil
}
