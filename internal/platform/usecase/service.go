// Package usecase implements the platform authentication services. It depends
// only on the platform ports and shared domain types: no Gin, sqlx or Redis
// imports are allowed here.
package usecase

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

// Dependencies groups the outbound ports the platform use cases require.
type Dependencies struct {
	Users        platformout.PlatformUsersRepository
	Sessions     platformout.RefreshSessionRepository
	Tokens       platformout.AccessTokenService
	Hasher       platformout.PasswordHasher
	OpaqueTokens platformout.OpaqueTokenGenerator
	IDs          platformout.IDGenerator
	Audit        platformout.PlatformAuditLogger
	Logger       *slog.Logger
}

type deps struct {
	Dependencies
	dummyPasswordHash string
}

func newDeps(dependencies Dependencies) (*deps, error) {
	d := &deps{Dependencies: dependencies}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	if d.Hasher == nil {
		return nil, customerrors.NewInternalServerError("platform usecase: password hasher is required")
	}
	// A real hash makes the "platform user not found" path spend the same
	// bcrypt work as a wrong password, so login timing does not reveal which
	// operator addresses exist. Fail startup rather than silently leaving it empty.
	hash, err := d.Hasher.HashPassword("timing-equalisation-placeholder")
	if err != nil {
		return nil, customerrors.WrapInternalServerError("platform usecase: generate dummy password hash", err)
	}
	if hash == "" {
		return nil, customerrors.NewInternalServerError("platform usecase: dummy password hash is empty")
	}
	d.dummyPasswordHash = hash
	return d, nil
}

// New builds every platform use case behind the PortIn surface.
func New(dependencies Dependencies) (*platformin.PortIn, error) {
	d, err := newDeps(dependencies)
	if err != nil {
		return nil, err
	}

	return &platformin.PortIn{
		Login:     &loginUsecase{d: d},
		Refresh:   &refreshUsecase{d: d},
		Logout:    &logoutUsecase{d: d},
		LogoutAll: &logoutAllUsecase{d: d},
		GetMe:     &getMeUsecase{d: d},
	}, nil
}

// issuePlatformTokens creates a refresh session and a signed platform access
// token. Platform sessions are never tenant scoped.
func (d *deps) issuePlatformTokens(
	ctx context.Context,
	user *platformdomain.PlatformUser,
	ip, userAgent string,
) (*platformin.TokenResponse, error) {
	rawRefresh, err := d.OpaqueTokens.Generate()
	if err != nil {
		return nil, err
	}
	tokenHash := d.OpaqueTokens.Hash(rawRefresh)

	sessionID, err := d.IDs.GenerateID(shareddomain.RefreshSessionIDPrefix)
	if err != nil {
		return nil, err
	}

	// Sign the access token before persisting the refresh session so a signing
	// failure cannot leave an orphaned refresh session in the store.
	accessToken, err := d.Tokens.GeneratePlatformToken(ctx, platformout.AccessTokenClaims{
		Subject:   user.ID(),
		Email:     user.Email().Value(),
		Role:      "platform",
		SessionID: sessionID,
		Type:      "platform",
	})
	if err != nil {
		return nil, err
	}

	if _, err := d.Sessions.Create(ctx, platformout.CreateRefreshSession{
		SessionID: sessionID,
		UserID:    user.ID(),
		TenantID:  uuid.Nil,
		TokenHash: tokenHash,
		UserAgent: userAgent,
		IP:        ip,
	}); err != nil {
		return nil, err
	}

	return &platformin.TokenResponse{
		AccessToken:  accessToken.Value,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    accessToken.ExpiresIn,
	}, nil
}

// recordAudit writes an append-only platform audit row. Auditing must never
// make the primary operation fail, so errors are logged and swallowed. The
// entry never carries a password or a raw token.
func (d *deps) recordAudit(
	ctx context.Context,
	eventType platformdomain.AuditEventType,
	actorID, actorEmail, ip, userAgent string,
	metadata map[string]string,
) {
	id, err := d.IDs.GenerateID(shareddomain.PlatformAuditIDPrefix)
	if err != nil {
		d.Logger.ErrorContext(ctx, "generate platform audit id", slog.String("error.message", err.Error()))
		return
	}
	entry, err := platformdomain.NewAuditLog(
		id, eventType, actorID, actorEmail, ip, userAgent, metadata,
	)
	if err != nil {
		d.Logger.ErrorContext(ctx, "build platform audit entry", slog.String("error.message", err.Error()))
		return
	}
	if err := d.Audit.Record(ctx, entry); err != nil {
		d.Logger.ErrorContext(ctx, "record platform audit entry", slog.String("error.message", err.Error()))
	}
}

func platformUserResponse(user *platformdomain.PlatformUser) platformin.PlatformUserResponse {
	return platformin.PlatformUserResponse{
		ID:        user.ID(),
		Email:     user.Email().Value(),
		Name:      user.Name(),
		CreatedAt: user.CreatedAt(),
		UpdatedAt: user.UpdatedAt(),
	}
}
