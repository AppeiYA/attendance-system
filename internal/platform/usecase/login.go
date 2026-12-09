package usecase

import (
	"context"
	"errors"

	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type loginUsecase struct {
	d *deps
}

func (u *loginUsecase) Execute(
	ctx context.Context,
	req platformin.LoginRequest,
) (*platformin.LoginResponse, error) {
	email, err := shareddomain.NewEmail(req.Email)
	if err != nil {
		u.d.recordAudit(
			ctx, platformdomain.AuditLoginFailed, "", "", req.IP, req.UserAgent,
			map[string]string{"reason": "invalid_email"},
		)
		return nil, platformout.ErrInvalidCredentials
	}

	user, err := u.d.Users.GetByEmail(ctx, email.Value())
	if err != nil {
		if errors.Is(err, platformout.ErrPlatformUserNotFound) {
			// Spend the same bcrypt work as a real comparison so the response
			// time does not reveal whether the address is registered.
			_ = u.d.Hasher.ComparePassword(u.d.dummyPasswordHash, req.Password)
			u.d.recordAudit(
				ctx, platformdomain.AuditLoginFailed, "", email.Value(), req.IP, req.UserAgent,
				map[string]string{"reason": "unknown_user"},
			)
			return nil, platformout.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := u.d.Hasher.ComparePassword(user.PasswordHash(), req.Password); err != nil {
		u.d.recordAudit(
			ctx, platformdomain.AuditLoginFailed, user.ID(), user.Email().Value(),
			req.IP, req.UserAgent, map[string]string{"reason": "invalid_password"},
		)
		return nil, platformout.ErrInvalidCredentials
	}

	if !user.IsActive() {
		u.d.recordAudit(
			ctx, platformdomain.AuditLoginFailed, user.ID(), user.Email().Value(),
			req.IP, req.UserAgent, map[string]string{"reason": "inactive"},
		)
		return nil, platformout.ErrInactiveAccount
	}

	tokens, err := u.d.issuePlatformTokens(ctx, user, req.IP, req.UserAgent)
	if err != nil {
		return nil, err
	}

	u.d.recordAudit(
		ctx, platformdomain.AuditLoginSucceeded, user.ID(), user.Email().Value(),
		req.IP, req.UserAgent, nil,
	)

	return &platformin.LoginResponse{
		Tokens: tokens,
		User:   platformUserResponse(user),
	}, nil
}

var _ platformin.LoginUseCase = (*loginUsecase)(nil)
