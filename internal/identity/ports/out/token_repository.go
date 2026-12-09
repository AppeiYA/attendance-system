package identityout

import (
	"context"
	"time"

	"github.com/AppeiYA/attendance-system/internal/identity/domain"
)

type TokenRepository interface {
	Create(ctx context.Context, token *domain.OneTimeToken) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.OneTimeToken, error)
	GetLatestActiveForUser(ctx context.Context, userID string, now time.Time) (*domain.OneTimeToken, error)
	CountCreatedSince(ctx context.Context, userID string, since time.Time) (int, error)
	InvalidateActiveForUser(ctx context.Context, userID string, at time.Time) error
	InvalidateActiveForUserExcept(ctx context.Context, userID, exceptHash string, at time.Time) error
	Consume(ctx context.Context, tokenHash, userID string, now time.Time) (*domain.OneTimeToken, error)
	DeleteByTokenHash(ctx context.Context, tokenHash string) error
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}

type VerificationTokenRepository = TokenRepository
type PasswordResetTokenRepository = TokenRepository
