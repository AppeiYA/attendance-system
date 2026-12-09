package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
)

type selectTenantUsecase struct {
	d *deps
}

func (u *selectTenantUsecase) Execute(
	ctx context.Context,
	req identityin.SelectTenantRequest,
) (*identityin.TokenResponse, error) {
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		return nil, identityout.ErrTenantNotFound
	}

	user, err := u.d.Users.GetUserByID(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive() {
		return nil, identityout.ErrInactiveAccount
	}

	membership, err := u.d.Tenants.GetMembership(ctx, user.ID(), tenantID)
	if err != nil {
		if errors.Is(err, identityout.ErrMembershipNotFound) {
			return nil, identitydomain.ErrNotAMember
		}
		return nil, err
	}
	if !membership.IsActive() {
		return nil, identitydomain.ErrMembershipInactive
	}

	tenant, err := u.d.Tenants.GetTenantByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if !tenant.IsActive() {
		return nil, identitydomain.ErrTenantInactive
	}

	// Selecting a tenant switches the caller's current session: the old,
	// unscoped refresh token is consumed before the tenant-scoped one is
	// issued.
	if req.RefreshToken != "" {
		if err := u.d.Sessions.Revoke(ctx, u.d.OpaqueTokens.Hash(req.RefreshToken)); err != nil &&
			!errors.Is(err, identityout.ErrRefreshSessionNotFound) &&
			!errors.Is(err, identityout.ErrRefreshSessionRevoked) {
			return nil, err
		}
	}

	tokens, err := u.d.issueUserTokens(
		ctx, user, tenantID, string(membership.Role()), req.IP, req.UserAgent,
	)
	if err != nil {
		return nil, err
	}

	return tokens, nil
}

type refreshUsecase struct {
	d *deps
}

func (u *refreshUsecase) Execute(
	ctx context.Context,
	req identityin.RefreshRequest,
) (*identityin.TokenResponse, error) {
	if req.RefreshToken == "" {
		return nil, identityout.ErrRefreshSessionNotFound
	}

	rawToken, err := u.d.OpaqueTokens.Generate()
	if err != nil {
		return nil, err
	}
	newHash := u.d.OpaqueTokens.Hash(rawToken)

	session, err := u.d.Sessions.Rotate(ctx, u.d.OpaqueTokens.Hash(req.RefreshToken), newHash)
	if err != nil {
		return nil, err
	}

	revokeNew := func() {
		_ = u.d.Sessions.Revoke(ctx, newHash)
	}

	user, err := u.d.Users.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, identityout.ErrUserNotFound) {
			revokeNew()
			return nil, identityout.ErrRefreshSessionRevoked
		}
		revokeNew()
		return nil, err
	}
	if !user.IsActive() {
		revokeNew()
		return nil, identityout.ErrInactiveAccount
	}
	if session.AuthVersion != user.AuthVersion() {
		revokeNew()
		return nil, identityout.ErrRefreshSessionRevoked
	}

	role := ""
	if session.TenantID != uuid.Nil {
		membership, err := u.d.Tenants.GetMembership(ctx, user.ID(), session.TenantID)
		if err != nil || !membership.IsActive() {
			revokeNew()
			return nil, identityout.ErrRefreshSessionRevoked
		}
		tenant, err := u.d.Tenants.GetTenantByID(ctx, session.TenantID)
		if err != nil || !tenant.IsActive() {
			revokeNew()
			return nil, identityout.ErrRefreshSessionRevoked
		}
		role = string(membership.Role())
	}

	accessToken, err := u.d.Tokens.GenerateUserToken(ctx, identityout.AccessTokenClaims{
		Subject:     user.ID(),
		Email:       user.Email().Value(),
		Role:        role,
		TenantID:    session.TenantID,
		SessionID:   session.SessionID,
		Type:        "user",
		AuthVersion: user.AuthVersion(),
	})
	if err != nil {
		revokeNew()
		return nil, err
	}

	response := &identityin.TokenResponse{
		AccessToken:  accessToken.Value,
		RefreshToken: rawToken,
		TokenType:    "Bearer",
		ExpiresIn:    accessToken.ExpiresIn,
		Role:         role,
	}
	if session.TenantID != uuid.Nil {
		response.TenantID = session.TenantID.String()
	}
	return response, nil
}
