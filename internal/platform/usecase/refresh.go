package usecase

import (
	"context"
	"errors"

	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
)

type refreshUsecase struct {
	d *deps
}

func (u *refreshUsecase) Execute(
	ctx context.Context,
	req platformin.RefreshRequest,
) (*platformin.TokenResponse, error) {
	if req.RefreshToken == "" {
		return nil, platformout.ErrRefreshSessionNotFound
	}

	rawRefresh, err := u.d.OpaqueTokens.Generate()
	if err != nil {
		return nil, err
	}
	newHash := u.d.OpaqueTokens.Hash(rawRefresh)

	session, err := u.d.Sessions.Rotate(
		ctx,
		u.d.OpaqueTokens.Hash(req.RefreshToken),
		newHash,
	)
	if err != nil {
		return nil, err
	}

	user, err := u.d.Users.GetByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, platformout.ErrPlatformUserNotFound) {
			_ = u.d.Sessions.Revoke(ctx, newHash)
			return nil, platformout.ErrRefreshSessionNotFound
		}
		return nil, err
	}
	if !user.IsActive() {
		_ = u.d.Sessions.Revoke(ctx, newHash)
		return nil, platformout.ErrInactiveAccount
	}

	accessToken, err := u.d.Tokens.GeneratePlatformToken(ctx, platformout.AccessTokenClaims{
		Subject:   user.ID(),
		Email:     user.Email().Value(),
		Role:      "platform",
		SessionID: session.SessionID,
		Type:      "platform",
	})
	if err != nil {
		_ = u.d.Sessions.Revoke(ctx, newHash)
		return nil, err
	}

	u.d.recordAudit(
		ctx, platformdomain.AuditTokenRefreshed, user.ID(), user.Email().Value(),
		req.IP, req.UserAgent, nil,
	)

	return &platformin.TokenResponse{
		AccessToken:  accessToken.Value,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    accessToken.ExpiresIn,
	}, nil
}

var _ platformin.RefreshUseCase = (*refreshUsecase)(nil)
