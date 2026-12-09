package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type registerUsecase struct {
	d *deps
}

func (u *registerUsecase) Execute(
	ctx context.Context,
	req identityin.RegisterRequest,
) (*identityin.RegisterResponse, error) {
	email, err := shareddomain.NewEmail(req.Email)
	if err != nil {
		return nil, err
	}
	password, err := identitydomain.NewPassword(req.Password)
	if err != nil {
		return nil, err
	}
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

	var userID string
	var verificationToken string
	var verificationExpiresAt time.Time
	var registeredUser *identitydomain.User

	err = u.d.Transactions.WithinGlobalTransaction(ctx, func(txctx context.Context) error {
		existing, err := u.d.Users.GetUserByEmail(txctx, email.Value())
		switch {
		case err == nil && existing != nil:
			return identityout.ErrEmailAlreadyRegistered
		case err != nil && !errors.Is(err, identityout.ErrUserNotFound):
			return err
		}

		userID, err = u.d.IDs.GenerateID(shareddomain.UserIDPrefix)
		if err != nil {
			return err
		}

		user, err := identitydomain.NewUser(
			userID, email, firstName, lastName, phoneNumber,
			passwordHashObject,
		)
		if err != nil {
			return err
		}
		if err := u.d.Users.SaveUser(txctx, user); err != nil {
			return err
		}
		registeredUser = user

		rawToken, err := u.d.OpaqueTokens.Generate()
		if err != nil {
			return err
		}
		tokenID, err := u.d.IDs.GenerateID(shareddomain.VerificationTokenIDPrefix)
		if err != nil {
			return err
		}
		token, err := identitydomain.NewOneTimeToken(
			tokenID,
			user.ID(),
			u.d.OpaqueTokens.Hash(rawToken),
			time.Now().UTC(),
			u.d.cfg.VerificationTokenTTL,
		)
		if err != nil {
			return err
		}
		if err := u.d.VerificationTokens.Create(txctx, token); err != nil {
			return err
		}
		verificationToken = rawToken
		verificationExpiresAt = token.ExpiresAt()

		if tenantName := req.TenantName; tenantName != "" {
			if err := u.createTenantWithOwner(txctx, user, tenantName); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if err := u.d.sendVerificationEmail(ctx, registeredUser, verificationToken, verificationExpiresAt); err != nil {
		tokenHash := u.d.OpaqueTokens.Hash(verificationToken)
		if cleanupErr := u.d.Transactions.WithinGlobalTransaction(ctx, func(txctx context.Context) error {
			return u.d.VerificationTokens.DeleteByTokenHash(txctx, tokenHash)
		}); cleanupErr != nil {
			u.d.Logger.WarnContext(ctx, "delete unqueued verification token failed",
				"user_id", registeredUser.ID(),
				"error.message", cleanupErr.Error())
		}
		return nil, err
	}

	return &identityin.RegisterResponse{UserID: userID}, nil
}

func (u *registerUsecase) createTenantWithOwner(
	ctx context.Context,
	user *identitydomain.User,
	name string,
) error {
	tenantID := uuid.New()
	tenant, err := identitydomain.NewTenant(tenantID, name, tenantSlug(name, tenantID))
	if err != nil {
		return err
	}
	if err := u.d.Tenants.SaveTenant(ctx, tenant); err != nil {
		return err
	}

	membershipID, err := u.d.IDs.GenerateID(shareddomain.MembershipIDPrefix)
	if err != nil {
		return err
	}
	membership, err := identitydomain.NewMembership(
		membershipID, user.ID(), tenantID, identitydomain.RoleOwner,
	)
	if err != nil {
		return err
	}
	return u.d.Tenants.SaveMembership(ctx, membership)
}
