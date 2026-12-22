// Package platformout defines the outbound ports of the platform module.
//
// Platform authentication deliberately reuses the shared identity token,
// session and password primitives. Aliasing them here keeps the platform
// boundary explicit without duplicating the security-critical adapters: a
// platform token is still signed and validated by the same service, but with
// the platform audience and token type.
package platformout

import (
	"context"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

type (
	PasswordHasher       = identityout.PasswordHasher
	OpaqueTokenGenerator = identityout.OpaqueTokenGenerator
	AccessTokenService   = identityout.AccessTokenService
	AccessTokenClaims    = identityout.AccessTokenClaims
	AccessToken          = identityout.AccessToken
	IDGenerator          = identityout.IDGenerator

	RefreshSessionRepository = identityout.RefreshSessionRepository
	CreateRefreshSession     = identityout.CreateRefreshSession
	CreateResult             = identityout.CreateResult
	EvictedSession           = identityout.EvictedSession
	RefreshSession           = identityout.RefreshSession
)

var (
	ErrInvalidCredentials = identityout.ErrInvalidCredentials
	ErrInactiveAccount    = identityout.ErrInactiveAccount

	ErrRefreshSessionNotFound = identityout.ErrRefreshSessionNotFound
	ErrRefreshSessionRevoked  = identityout.ErrRefreshSessionRevoked
	ErrRefreshSessionReused   = identityout.ErrRefreshSessionReused
	ErrRefreshSessionStore    = identityout.ErrRefreshSessionStore

	ErrPlatformUserNotFound           = customerrors.NewNotFoundError("platform user not found")
	ErrPlatformEmailAlreadyRegistered = customerrors.NewConflictError(
		"a platform user with this email already exists",
	)
)

// PlatformUsersRepository persists platform operators. Platform users are a
// separate identity space from tenant users and are never self-registered.
type PlatformUsersRepository interface {
	Save(ctx context.Context, user *platformdomain.PlatformUser) error
	GetByEmail(ctx context.Context, email string) (*platformdomain.PlatformUser, error)
	GetByID(ctx context.Context, id string) (*platformdomain.PlatformUser, error)
	Update(ctx context.Context, user *platformdomain.PlatformUser) error
}

// PlatformAuditLogger appends platform audit records. The table is
// append-only, so the port has no update or delete operation.
type PlatformAuditLogger interface {
	Record(ctx context.Context, entry *platformdomain.AuditLog) error
}
