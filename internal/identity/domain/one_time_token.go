package domain

import (
	"time"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrTokenIDRequired     = customerrors.NewInternalServerError("token id is required")
	ErrTokenUserIDRequired = customerrors.NewInternalServerError("token user id is required")
	ErrTokenHashRequired   = customerrors.NewInternalServerError("token hash is required")
	ErrTokenTTLInvalid     = customerrors.NewInternalServerError("token TTL must be positive")
	ErrTokenAlreadyUsed    = customerrors.NewBadRequestError("token has already been used")
	ErrTokenExpired        = customerrors.NewBadRequestError("token has expired")
	ErrInvalidToken        = customerrors.NewBadRequestError("invalid or expired token")
)

// OneTimeToken is the persisted state of an email-verification or
// password-reset token. The raw token is never stored: only its SHA-256 hash.
type OneTimeToken struct {
	id        string
	userID    string
	tokenHash string
	expiresAt time.Time
	usedAt    *time.Time
	createdAt time.Time
}

func NewOneTimeToken(id, userID, tokenHash string, now time.Time, ttl time.Duration) (*OneTimeToken, error) {
	if id == "" {
		return nil, ErrTokenIDRequired
	}
	if userID == "" {
		return nil, ErrTokenUserIDRequired
	}
	if tokenHash == "" {
		return nil, ErrTokenHashRequired
	}
	if ttl <= 0 {
		return nil, ErrTokenTTLInvalid
	}

	now = now.UTC()
	return &OneTimeToken{
		id:        id,
		userID:    userID,
		tokenHash: tokenHash,
		expiresAt: now.Add(ttl),
		createdAt: now,
	}, nil
}

func ReconstituteOneTimeToken(
	id, userID, tokenHash string,
	expiresAt time.Time,
	usedAt *time.Time,
	createdAt time.Time,
) *OneTimeToken {
	return &OneTimeToken{
		id:        id,
		userID:    userID,
		tokenHash: tokenHash,
		expiresAt: expiresAt,
		usedAt:    usedAt,
		createdAt: createdAt,
	}
}

func (t *OneTimeToken) ID() string {
	return t.id
}

func (t *OneTimeToken) UserID() string {
	return t.userID
}

func (t *OneTimeToken) TokenHash() string {
	return t.tokenHash
}

func (t *OneTimeToken) ExpiresAt() time.Time {
	return t.expiresAt
}

func (t *OneTimeToken) UsedAt() *time.Time {
	return t.usedAt
}

func (t *OneTimeToken) CreatedAt() time.Time {
	return t.createdAt
}

func (t *OneTimeToken) IsExpired(now time.Time) bool {
	return !t.expiresAt.After(now)
}

func (t *OneTimeToken) IsUsed() bool {
	return t.usedAt != nil
}

func (t *OneTimeToken) IsActive(now time.Time) bool {
	return !t.IsUsed() && !t.IsExpired(now)
}

func (t *OneTimeToken) MarkUsed(at time.Time) error {
	if t.usedAt != nil {
		return ErrTokenAlreadyUsed
	}
	usedAt := at.UTC()
	t.usedAt = &usedAt
	return nil
}
