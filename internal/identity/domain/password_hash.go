package domain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidPasswordHash = customerrors.NewInternalServerError("invalid password hash")
)

// PasswordHash wraps the encoded hash produced by the infrastructure hasher.
// The domain never sees the cleartext after hashing.
type PasswordHash struct {
	value string
}

func NewPasswordHash(value string) (*PasswordHash, error) {
	if value == "" {
		return nil, ErrInvalidPasswordHash
	}
	return &PasswordHash{value: value}, nil
}

func (p *PasswordHash) Value() string {
	if p == nil {
		return ""
	}
	return p.value
}
