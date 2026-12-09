package usecase

import (
	"context"
	"errors"
	"time"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type forgotPasswordUsecase struct {
	d *deps
}

// Execute is intentionally indistinguishable for unknown, inactive, throttled
// and known addresses: the handler always answers with the same message.
func (u *forgotPasswordUsecase) Execute(
	ctx context.Context,
	req identityin.ForgotPasswordRequest,
) error {
	email, err := shareddomain.NewEmail(req.Email)
	if err != nil {
		return nil
	}

	now := time.Now().UTC()
	var user *identitydomain.User
	var rawToken string
	var expiresAt time.Time

	err = u.d.Transactions.WithinGlobalTransaction(ctx, func(ctx context.Context) error {
		found, err := u.d.Users.GetUserByEmail(ctx, email.Value())
		if errors.Is(err, identityout.ErrUserNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if !found.IsActive() {
			return nil
		}

		createdLastHour, err := u.d.PasswordResetTokens.CountCreatedSince(
			ctx, found.ID(), now.Add(-time.Hour),
		)
		if err != nil {
			return err
		}
		if createdLastHour >= u.d.cfg.PasswordResetMaxPerHour {
			return nil
		}

		latest, err := u.d.PasswordResetTokens.GetLatestActiveForUser(ctx, found.ID(), now)
		if err == nil && now.Sub(latest.CreatedAt()) < u.d.cfg.PasswordResetRequestCooldown {
			return nil
		}
		if err != nil && !errors.Is(err, identityout.ErrTokenNotFound) {
			return err
		}

		generated, err := u.d.OpaqueTokens.Generate()
		if err != nil {
			return err
		}
		tokenID, err := u.d.IDs.GenerateID(shareddomain.PasswordResetTokenIDPrefix)
		if err != nil {
			return err
		}
		token, err := identitydomain.NewOneTimeToken(
			tokenID,
			found.ID(),
			u.d.OpaqueTokens.Hash(generated),
			now,
			u.d.cfg.PasswordResetTokenTTL,
		)
		if err != nil {
			return err
		}
		if err := u.d.PasswordResetTokens.Create(ctx, token); err != nil {
			return err
		}

		user = found
		rawToken = generated
		expiresAt = token.ExpiresAt()
		return nil
	})
	if err != nil {
		return err
	}

	if user != nil && rawToken != "" {
		tokenHash := u.d.OpaqueTokens.Hash(rawToken)
		if err := u.d.sendPasswordResetEmail(ctx, user, rawToken, expiresAt); err != nil {
			u.d.Logger.WarnContext(ctx, "queue password reset email failed",
				"user_id", user.ID(),
				"error.message", err.Error())
			cleanupErr := u.d.Transactions.WithinGlobalTransaction(ctx, func(ctx context.Context) error {
				return u.d.PasswordResetTokens.DeleteByTokenHash(ctx, tokenHash)
			})
			if cleanupErr != nil {
				u.d.Logger.WarnContext(ctx, "delete undelivered password reset token failed",
					"user_id", user.ID(),
					"error.message", cleanupErr.Error())
			}
			return nil
		}

		if err := u.d.Transactions.WithinGlobalTransaction(ctx, func(ctx context.Context) error {
			return u.d.PasswordResetTokens.InvalidateActiveForUserExcept(
				ctx, user.ID(), tokenHash, time.Now().UTC(),
			)
		}); err != nil {
			return err
		}
	}
	return nil
}

type resetPasswordUsecase struct {
	d *deps
}

func (u *resetPasswordUsecase) Execute(
	ctx context.Context,
	req identityin.ResetPasswordRequest,
) error {
	if req.Token == "" {
		return identityout.ErrTokenNotFound
	}
	password, err := identitydomain.NewPassword(req.Password)
	if err != nil {
		return err
	}
	hashed, err := u.d.Hasher.HashPassword(password.Value())
	if err != nil {
		return err
	}
	passwordHash, err := identitydomain.NewPasswordHash(hashed)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	tokenHash := u.d.OpaqueTokens.Hash(req.Token)
	var userID string

	err = u.d.Transactions.WithinGlobalTransaction(ctx, func(ctx context.Context) error {
		token, err := u.d.PasswordResetTokens.GetByTokenHash(ctx, tokenHash)
		if err != nil || !token.IsActive(now) {
			return identityout.ErrTokenNotFound
		}

		user, err := u.d.Users.GetUserByID(ctx, token.UserID())
		if err != nil {
			return identityout.ErrTokenNotFound
		}
		if !user.IsActive() {
			return identityout.ErrTokenNotFound
		}

		if _, err := u.d.PasswordResetTokens.Consume(ctx, tokenHash, user.ID(), now); err != nil {
			return identityout.ErrTokenNotFound
		}

		if err := user.ChangePassword(passwordHash); err != nil {
			return err
		}
		if err := u.d.Users.UpdateUserPassword(ctx, user); err != nil {
			return err
		}
		userID = user.ID()
		return nil
	})
	if err != nil {
		return err
	}

	// A password reset terminates every existing session. Redis is not part of
	// the SQL transaction, so this happens after the commit.
	if userID != "" {
		if err := u.d.Sessions.RevokeAll(ctx, userID); err != nil {
			u.d.Logger.WarnContext(ctx, "revoke sessions after password reset failed",
				"error.message", err.Error())
		}
	}
	return nil
}

type changePasswordUsecase struct {
	d *deps
}

func (u *changePasswordUsecase) Execute(
	ctx context.Context,
	req identityin.ChangePasswordRequest,
) error {
	if req.UserID == "" {
		return identityout.ErrInvalidCredentials
	}

	user, err := u.d.Users.GetUserByID(ctx, req.UserID)
	if err != nil {
		return err
	}
	if !user.IsActive() {
		return identityout.ErrInactiveAccount
	}

	if err := u.d.Hasher.ComparePassword(user.PasswordHash().Value(), req.CurrentPassword); err != nil {
		return errInvalidCurrentPassword
	}

	password, err := identitydomain.NewPassword(req.NewPassword)
	if err != nil {
		return err
	}
	hashed, err := u.d.Hasher.HashPassword(password.Value())
	if err != nil {
		return err
	}
	passwordHash, err := identitydomain.NewPasswordHash(hashed)
	if err != nil {
		return err
	}

	if err := user.ChangePassword(passwordHash); err != nil {
		return err
	}
	if err := u.d.Users.UpdateUserPassword(ctx, user); err != nil {
		return err
	}

	if err := u.d.Sessions.RevokeAll(ctx, user.ID()); err != nil {
		u.d.Logger.WarnContext(ctx, "revoke sessions after password change failed",
			"error.message", err.Error())
	}
	return nil
}
