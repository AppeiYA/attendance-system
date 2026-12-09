package usecase

import (
	"context"
	"errors"

	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
)

type logoutUsecase struct {
	d *deps
}

// Execute revokes the session that owns the supplied refresh token. Logging out
// with an already revoked or unknown token is treated as success: the caller's
// intent (that the token no longer works) is already satisfied.
func (u *logoutUsecase) Execute(
	ctx context.Context,
	req platformin.LogoutRequest,
) error {
	if req.RefreshToken == "" {
		return nil
	}
	err := u.d.Sessions.Revoke(ctx, u.d.OpaqueTokens.Hash(req.RefreshToken))
	if err != nil &&
		!errors.Is(err, platformout.ErrRefreshSessionNotFound) &&
		!errors.Is(err, platformout.ErrRefreshSessionRevoked) {
		return err
	}

	u.d.recordAudit(
		ctx, platformdomain.AuditLoggedOut, "", "", req.IP, req.UserAgent, nil,
	)
	return nil
}

type logoutAllUsecase struct {
	d *deps
}

func (u *logoutAllUsecase) Execute(
	ctx context.Context,
	req platformin.LogoutAllRequest,
) error {
	if req.UserID == "" {
		return platformout.ErrRefreshSessionNotFound
	}
	if err := u.d.Sessions.RevokeAll(ctx, req.UserID); err != nil {
		return err
	}

	u.d.recordAudit(
		ctx, platformdomain.AuditLoggedOutAll, req.UserID, "", req.IP, req.UserAgent, nil,
	)
	return nil
}

var (
	_ platformin.LogoutUseCase    = (*logoutUsecase)(nil)
	_ platformin.LogoutAllUseCase = (*logoutAllUsecase)(nil)
)
