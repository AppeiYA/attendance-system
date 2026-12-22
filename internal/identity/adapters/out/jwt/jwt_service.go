// Package jwtadapter issues and verifies the short-lived RS256 access tokens
// used by both user and platform authentication.
package jwtadapter

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidToken      = customerrors.NewUnauthorizedError("invalid or expired access token")
	ErrInvalidSigningKey = customerrors.NewInternalServerError("jwt: invalid signing key")
)

const (
	tokenTypeUser     = "user"
	tokenTypePlatform = "platform"
)

// Claims carries the identity data plus the explicit token type. User and
// platform tokens are also separated by audience, so a user token can never be
// accepted by the platform middleware even if the signature is valid.
type Claims struct {
	Email       string `json:"email,omitempty"`
	Role        string `json:"role,omitempty"`
	TenantID    string `json:"tenant_id,omitempty"`
	SessionID   string `json:"sid,omitempty"`
	TokenType   string `json:"typ"`
	AuthVersion int64  `json:"av"`
	jwt.RegisteredClaims
}

type Service struct {
	privateKey        *rsa.PrivateKey
	publicKeys        map[string]*rsa.PublicKey
	activeKeyID       string
	issuer            string
	userAudience      string
	platformAudience  string
	userAccessTTL     time.Duration
	platformAccessTTL time.Duration
	leeway            time.Duration
	now               func() time.Time
}

var _ identityout.AccessTokenService = (*Service)(nil)

func NewService(cfg config.IdentityConfig) (*Service, error) {
	privateKey, err := parseRSAPrivateKey(cfg.PrivateKeyPEM)
	if err != nil {
		return nil, err
	}

	publicKeys := make(map[string]*rsa.PublicKey, len(cfg.PublicKeysPEM))
	for kid, pemBytes := range cfg.PublicKeysPEM {
		key, err := parseRSAPublicKey(pemBytes)
		if err != nil {
			return nil, customerrors.WrapInternalServerError(fmt.Sprintf("jwt: parse public key %q", kid), err)
		}
		publicKeys[kid] = key
	}
	if _, ok := publicKeys[cfg.ActiveKeyID]; !ok {
		return nil, customerrors.NewInternalServerError(fmt.Sprintf("active key id %q has no public key", cfg.ActiveKeyID))
	}

	return &Service{
		privateKey:        privateKey,
		publicKeys:        publicKeys,
		activeKeyID:       cfg.ActiveKeyID,
		issuer:            cfg.Issuer,
		userAudience:      cfg.UserAudience,
		platformAudience:  cfg.PlatformAudience,
		userAccessTTL:     cfg.UserAccessTTL,
		platformAccessTTL: cfg.PlatformAccessTTL,
		leeway:            cfg.Leeway,
		now:               func() time.Time { return time.Now().UTC() },
	}, nil
}

func (s *Service) GenerateUserToken(
	_ context.Context,
	claims identityout.AccessTokenClaims,
) (*identityout.AccessToken, error) {
	return s.generate(claims, tokenTypeUser, s.userAudience, s.userAccessTTL)
}

func (s *Service) GeneratePlatformToken(
	_ context.Context,
	claims identityout.AccessTokenClaims,
) (*identityout.AccessToken, error) {
	return s.generate(claims, tokenTypePlatform, s.platformAudience, s.platformAccessTTL)
}

func (s *Service) generate(
	claims identityout.AccessTokenClaims,
	tokenType, audience string,
	ttl time.Duration,
) (*identityout.AccessToken, error) {
	if claims.Subject == "" {
		return nil, ErrInvalidToken
	}
	if ttl <= 0 {
		return nil, ErrInvalidSigningKey
	}

	now := s.now()
	registered := jwt.RegisteredClaims{
		Issuer:    s.issuer,
		Subject:   claims.Subject,
		Audience:  jwt.ClaimStrings{audience},
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
	}

	tenantID := ""
	if claims.TenantID != uuid.Nil {
		tenantID = claims.TenantID.String()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, Claims{
		Email:            claims.Email,
		Role:             claims.Role,
		TenantID:         tenantID,
		SessionID:        claims.SessionID,
		TokenType:        tokenType,
		AuthVersion:      claims.AuthVersion,
		RegisteredClaims: registered,
	})
	token.Header["kid"] = s.activeKeyID

	signed, err := token.SignedString(s.privateKey)
	if err != nil {
		return nil, err
	}

	return &identityout.AccessToken{
		Value:     signed,
		ExpiresIn: int64(ttl / time.Second),
	}, nil
}

func (s *Service) ValidateUserToken(
	_ context.Context,
	rawToken string,
) (*identityout.AccessTokenClaims, error) {
	return s.validate(rawToken, tokenTypeUser, s.userAudience)
}

func (s *Service) ValidatePlatformToken(
	_ context.Context,
	rawToken string,
) (*identityout.AccessTokenClaims, error) {
	return s.validate(rawToken, tokenTypePlatform, s.platformAudience)
}

func (s *Service) validate(
	rawToken, expectedType, audience string,
) (*identityout.AccessTokenClaims, error) {
	if rawToken == "" {
		return nil, ErrInvalidToken
	}

	keyFunc := func(token *jwt.Token) (any, error) {
		kid, ok := token.Header["kid"].(string)
		if !ok || kid == "" {
			return nil, ErrInvalidToken
		}
		key, ok := s.publicKeys[kid]
		if !ok {
			return nil, ErrInvalidToken
		}
		return key, nil
	}

	parsed, err := jwt.ParseWithClaims(
		rawToken,
		&Claims{},
		keyFunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(s.leeway),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := parsed.Claims.(*Claims)
	if !ok || claims.Subject == "" || claims.TokenType != expectedType {
		return nil, ErrInvalidToken
	}

	tenantID := uuid.Nil
	if claims.TenantID != "" {
		parsedTenant, err := uuid.Parse(claims.TenantID)
		if err != nil {
			return nil, ErrInvalidToken
		}
		tenantID = parsedTenant
	}

	return &identityout.AccessTokenClaims{
		Subject:     claims.Subject,
		Email:       claims.Email,
		Role:        claims.Role,
		TenantID:    tenantID,
		SessionID:   claims.SessionID,
		Type:        claims.TokenType,
		AuthVersion: claims.AuthVersion,
	}, nil
}

func parseRSAPrivateKey(raw []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, ErrInvalidSigningKey
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	anyKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, customerrors.WrapInternalServerError(
			"jwt: parse invalid private signing key",
			errors.Join(ErrInvalidSigningKey, err),
		)
	}
	key, ok := anyKey.(*rsa.PrivateKey)
	if !ok {
		return nil, ErrInvalidSigningKey
	}
	return key, nil
}

func parseRSAPublicKey(raw []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, ErrInvalidSigningKey
	}
	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}
	anyKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, customerrors.WrapInternalServerError(
			"jwt: parse invalid public signing key",
			errors.Join(ErrInvalidSigningKey, err),
		)
	}
	key, ok := anyKey.(*rsa.PublicKey)
	if !ok {
		return nil, ErrInvalidSigningKey
	}
	return key, nil
}
