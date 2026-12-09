package identityout

import (
	"context"

	"github.com/google/uuid"
)

// AccessTokenClaims is the identity recovered from a validated access token.
type AccessTokenClaims struct {
	Subject     string
	Email       string
	Role        string
	TenantID    uuid.UUID
	SessionID   string
	Type        string
	AuthVersion int64
}

// AccessToken is a signed, short-lived JWT plus its lifetime in seconds.
type AccessToken struct {
	Value     string
	ExpiresIn int64
}

// AccessTokenService issues and validates RS256 access tokens. User and
// platform tokens have different audiences and a type claim; each validator
// only accepts its own kind.
type AccessTokenService interface {
	GenerateUserToken(ctx context.Context, claims AccessTokenClaims) (*AccessToken, error)
	GeneratePlatformToken(ctx context.Context, claims AccessTokenClaims) (*AccessToken, error)
	ValidateUserToken(ctx context.Context, token string) (*AccessTokenClaims, error)
	ValidatePlatformToken(ctx context.Context, token string) (*AccessTokenClaims, error)
}
