package domain

import (
	"crypto/subtle"
	"strings"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidInvitationTokenHash = customerrors.NewInternalServerError("invalid invitation token hash")
)

// InvitationTokenHash wraps the hashed invitation token. Raw invitation tokens
// are never stored inside the domain aggregate.
type InvitationTokenHash struct {
	value string
}

func NewInvitationTokenHash(value string) (*InvitationTokenHash, error) {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) != 64 {
		return nil, ErrInvalidInvitationTokenHash
	}
	for _, char := range trimmed {
		if !('0' <= char && char <= '9') && !('a' <= char && char <= 'f') {
			return nil, ErrInvalidInvitationTokenHash
		}
	}
	return &InvitationTokenHash{value: trimmed}, nil
}

func (h *InvitationTokenHash) Value() string {
	if h == nil {
		return ""
	}
	return h.value
}

func (h *InvitationTokenHash) IsZero() bool {
	return h == nil || h.value == ""
}

func (h *InvitationTokenHash) Equals(other *InvitationTokenHash) bool {
	if h == nil || other == nil {
		return h == other
	}
	return subtle.ConstantTimeCompare([]byte(h.value), []byte(other.value)) == 1
}
