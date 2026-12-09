package domain

import (
	"strings"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

const (
	// MinPasswordLength and MaxPasswordLength are the only length rules. The
	// policy deliberately has no composition rules: length and a common
	// password denylist protect better than forced symbols.
	MinPasswordLength = 10
	MaxPasswordLength = 128
)

var (
	ErrPasswordRequired  = customerrors.NewBadRequestError("password is required")
	ErrPasswordTooShort  = customerrors.NewBadRequestError("password must be at least 10 characters long")
	ErrPasswordTooLong   = customerrors.NewBadRequestError("password must be at most 128 characters long")
	ErrPasswordTooCommon = customerrors.NewBadRequestError("password is too common; choose a less predictable password")
)

// commonPasswords is a small, deliberately curated denylist. It is checked
// case-insensitively and covers the passwords that dominate credential-stuffing
// lists; it is not meant to be an exhaustive breach corpus.
var commonPasswords = map[string]struct{}{
	"1234567890":    {},
	"123456789":     {},
	"12345678":      {},
	"1234567":       {},
	"123456":        {},
	"password":      {},
	"password1":     {},
	"password123":   {},
	"password1234":  {},
	"passw0rd":      {},
	"p@ssw0rd":      {},
	"qwerty123":     {},
	"qwertyuiop":    {},
	"letmein123":    {},
	"welcome123":    {},
	"admin12345":    {},
	"administrator": {},
	"iloveyou123":   {},
	"abc123456":     {},
	"1111111111":    {},
	"0000000000":    {},
	"changeme123":   {},
	"changeme":      {},
	"football123":   {},
	"baseball123":   {},
	"dragon123":     {},
	"monkey123":     {},
	"sunshine123":   {},
	"princess123":   {},
	"trustno1":      {},
}

// Password is a validated cleartext password. It exists only inside the request
// path and is never persisted or logged.
type Password struct {
	value string
}

// NewPassword validates a password against the domain policy.
func NewPassword(value string) (*Password, error) {
	if err := ValidatePassword(value); err != nil {
		return nil, err
	}
	return &Password{value: value}, nil
}

// ValidatePassword is the single domain function that owns the password policy.
// It is exported so password-reset and password-change flows enforce exactly
// the same rules as registration.
func ValidatePassword(password string) error {
	if password == "" {
		return ErrPasswordRequired
	}

	// Count runes, not bytes: a 10-character policy should not accept five
	// multi-byte characters while rejecting ten ASCII ones.
	length := len([]rune(password))
	if length < MinPasswordLength {
		return ErrPasswordTooShort
	}
	if length > MaxPasswordLength {
		return ErrPasswordTooLong
	}

	normalized := strings.ToLower(strings.TrimSpace(password))
	if _, ok := commonPasswords[normalized]; ok {
		return ErrPasswordTooCommon
	}

	return nil
}

// Value returns the cleartext password. Callers must not persist or log it.
func (p *Password) Value() string {
	return p.value
}
