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

type verifyEmailUsecase struct {
	d *deps
}

func (u *verifyEmailUsecase) Execute(ctx context.Context, req identityin.VerifyEmailRequest) error {
	if req.Token == "" {
		return identityout.ErrTokenNotFound
	}

	now := time.Now().UTC()
	tokenHash := u.d.OpaqueTokens.Hash(req.Token)

	return u.d.Transactions.WithinGlobalTransaction(ctx, func(ctx context.Context) error {
		token, err := u.d.VerificationTokens.GetByTokenHash(ctx, tokenHash)
		if err != nil {
			return identityout.ErrTokenNotFound
		}
		if !token.IsActive(now) {
			return identityout.ErrTokenNotFound
		}

		user, err := u.d.Users.GetUserByID(ctx, token.UserID())
		if err != nil {
			return identityout.ErrTokenNotFound
		}
		if !user.IsActive() {
			return identityout.ErrTokenNotFound
		}

		if _, err := u.d.VerificationTokens.Consume(ctx, tokenHash, user.ID(), now); err != nil {
			return identityout.ErrTokenNotFound
		}

		user.VerifyEmail()
		if err := u.d.Users.UpdateUser(ctx, user); err != nil {
			return err
		}
		return nil
	})
}

type resendVerificationUsecase struct {
	d *deps
}

func (u *resendVerificationUsecase) Execute(
	ctx context.Context,
	req identityin.ResendVerificationRequest,
) error {
	email, err := shareddomain.NewEmail(req.Email)
	if err != nil {
		// Never reveal whether the address exists.
		return nil
	}

	var user *identitydomain.User
	var rawToken string
	var expiresAt time.Time
	var tokenHash string

	now := time.Now().UTC()
	err = u.d.Transactions.WithinGlobalTransaction(ctx, func(ctx context.Context) error {
		found, err := u.d.Users.GetUserByEmail(ctx, email.Value())
		if errors.Is(err, identityout.ErrUserNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if !found.IsActive() || found.IsEmailVerified() {
			return nil
		}
		user = found

		latest, err := u.d.VerificationTokens.GetLatestActiveForUser(ctx, found.ID(), now)
		if err == nil && now.Sub(latest.CreatedAt()) < u.d.cfg.VerificationResendCooldown {
			return nil
		}
		if err != nil && !errors.Is(err, identityout.ErrTokenNotFound) {
			return err
		}

		generated, err := u.d.OpaqueTokens.Generate()
		if err != nil {
			return err
		}
		tokenID, err := u.d.IDs.GenerateID(shareddomain.VerificationTokenIDPrefix)
		if err != nil {
			return err
		}
		tokenHash = u.d.OpaqueTokens.Hash(generated)
		token, err := identitydomain.NewOneTimeToken(
			tokenID,
			found.ID(),
			tokenHash,
			now,
			u.d.cfg.VerificationTokenTTL,
		)
		if err != nil {
			return err
		}
		if err := u.d.VerificationTokens.Create(ctx, token); err != nil {
			return err
		}
		rawToken = generated
		expiresAt = token.ExpiresAt()
		return nil
	})
	if err != nil {
		return err
	}

	if rawToken != "" && user != nil {
		if err := u.d.sendVerificationEmail(ctx, user, rawToken, expiresAt); err != nil {
			u.d.Logger.WarnContext(ctx, "queue verification email failed",
				"user_id", user.ID(),
				"error.message", err.Error())
			cleanupErr := u.d.Transactions.WithinGlobalTransaction(ctx, func(ctx context.Context) error {
				return u.d.VerificationTokens.DeleteByTokenHash(ctx, tokenHash)
			})
			if cleanupErr != nil {
				u.d.Logger.WarnContext(ctx, "delete unqueued verification token failed",
					"user_id", user.ID(),
					"error.message", cleanupErr.Error())
			}
			return nil
		}
		if err := u.d.Transactions.WithinGlobalTransaction(ctx, func(ctx context.Context) error {
			return u.d.VerificationTokens.InvalidateActiveForUserExcept(
				ctx, user.ID(), tokenHash, time.Now().UTC(),
			)
		}); err != nil {
			return err
		}
	}
	return nil
}
