package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

type loginUsecase struct {
	d *deps
}

func (u *loginUsecase) Execute(
	ctx context.Context,
	req identityin.LoginRequest,
) (*identityin.LoginResponse, error) {
	email, err := shareddomain.NewEmail(req.Email)
	if err != nil {
		return nil, identityout.ErrInvalidCredentials
	}

	user, err := u.d.Users.GetUserByEmail(ctx, email.Value())
	if err != nil {
		if errors.Is(err, identityout.ErrUserNotFound) {
			_ = u.d.Hasher.ComparePassword(u.d.dummyPasswordHash, req.Password)
			return nil, identityout.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := u.d.Hasher.ComparePassword(user.PasswordHash().Value(), req.Password); err != nil {
		return nil, identityout.ErrInvalidCredentials
	}

	if !user.IsActive() {
		return nil, identityout.ErrInvalidCredentials
	}

	if !user.IsEmailVerified() {
		return nil, identityout.ErrInvalidCredentials
	}

	memberships, err := u.d.Tenants.ListMembershipsForUser(ctx, user.ID())
	if err != nil {
		return nil, err
	}
	memberships = activeMemberships(memberships)

	var selected identityout.MembershipWithTenant
	selectionRequired := false

	switch {
	case req.TenantID != "":
		tenantID, err := uuid.Parse(req.TenantID)
		if err != nil {
			return nil, identityout.ErrTenantNotFound
		}
		found, ok := findMembership(memberships, tenantID)
		if !ok {
			return nil, identitydomain.ErrNotAMember
		}
		selected = found
	case len(memberships) == 1:
		selected = memberships[0]
	case len(memberships) > 1:
		// The user must choose. Issue a non-tenant-scoped token so the
		// selection endpoint can authenticate the request.
		selectionRequired = true
	default:
		// A user without memberships can still use identity endpoints.
	}

	var tenantID uuid.UUID
	role := ""
	if selected.Membership != nil {
		tenantID = selected.Tenant.ID()
		role = string(selected.Membership.Role())
	}

	// MFA extension point: a second-factor challenge belongs here, after the
	// password and verification checks succeed but before any refresh session
	// or access token is issued. Keeping issuance in issueUserTokens means a
	// future challenge flow can reuse the same token creation path.
	tokens, err := u.d.issueUserTokens(ctx, user, tenantID, role, req.IP, req.UserAgent)
	if err != nil {
		return nil, err
	}

	response := &identityin.LoginResponse{
		Tokens:                  tokens,
		TenantSelectionRequired: selectionRequired,
	}
	if selectionRequired {
		response.Tenants = tenantSummaries(memberships)
	}
	return response, nil
}

func tenantPointer(tenantID uuid.UUID) *uuid.UUID {
	if tenantID == uuid.Nil {
		return nil
	}
	id := tenantID
	return &id
}
