package usecase

import (
	"context"

	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type getMeUsecase struct {
	d *deps
}

func (u *getMeUsecase) Execute(ctx context.Context, userID string) (*identityin.MeResponse, error) {
	user, err := u.d.Users.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive() {
		return nil, identityout.ErrInactiveAccount
	}

	memberships, err := u.d.Tenants.ListMembershipsForUser(ctx, user.ID())
	if err != nil {
		return nil, err
	}

	return &identityin.MeResponse{
		User:    userResponse(user),
		Tenants: tenantSummaries(activeMemberships(memberships)),
	}, nil
}

type updateMeUsecase struct {
	d *deps
}

func (u *updateMeUsecase) Execute(
	ctx context.Context,
	req identityin.UpdateMeRequest,
) (*identityin.UserResponse, error) {
	user, err := u.d.Users.GetUserByID(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive() {
		return nil, identityout.ErrInactiveAccount
	}

	phoneNumber, err := shareddomain.NewOptionalPhoneNumber(req.PhoneNumber)
	if err != nil {
		return nil, err
	}

	if err := user.UpdateProfile(req.FirstName, req.LastName, phoneNumber); err != nil {
		return nil, err
	}
	if err := u.d.Users.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	response := userResponse(user)
	return &response, nil
}
