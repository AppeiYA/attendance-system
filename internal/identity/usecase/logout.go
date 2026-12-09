package usecase

import (
	"context"
	"errors"

	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
)

type logoutUsecase struct {
	d *deps
}

func (u *logoutUsecase) Execute(ctx context.Context, req identityin.LogoutRequest) error {
	if req.RefreshToken == "" {
		return nil
	}
	err := u.d.Sessions.Revoke(ctx, u.d.OpaqueTokens.Hash(req.RefreshToken))
	if err != nil &&
		!errors.Is(err, identityout.ErrRefreshSessionNotFound) &&
		!errors.Is(err, identityout.ErrRefreshSessionRevoked) {
		return err
	}
	return nil
}

type logoutAllUsecase struct {
	d *deps
}

func (u *logoutAllUsecase) Execute(ctx context.Context, req identityin.LogoutAllRequest) error {
	if req.UserID == "" {
		return identityout.ErrRefreshSessionNotFound
	}
	if err := u.d.Sessions.RevokeAll(ctx, req.UserID); err != nil {
		return err
	}
	return nil
}
