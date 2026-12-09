package usecase

import (
	"context"

	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
)

type getMeUsecase struct {
	d *deps
}

func (u *getMeUsecase) Execute(
	ctx context.Context,
	userID string,
) (*platformin.MeResponse, error) {
	user, err := u.d.Users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive() {
		return nil, platformout.ErrInactiveAccount
	}
	return &platformin.MeResponse{User: platformUserResponse(user)}, nil
}

var _ platformin.GetMeUseCase = (*getMeUsecase)(nil)
