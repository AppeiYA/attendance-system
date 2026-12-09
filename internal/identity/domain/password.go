package domain

import (
	"strings"
	"unicode"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

const (
	MinPasswordLength = 10
	MaxPasswordLength = 128

	passwordSpecialCharacters = "@$!%*?&"
)

var (
	ErrPasswordRequired    = customerrors.NewBadRequestError("password is required")
	ErrPasswordTooShort    = customerrors.NewBadRequestError("password must be at least 10 characters long")
	ErrPasswordTooLong     = customerrors.NewBadRequestError("password must be at most 128 characters long")
	ErrPasswordTooCommon   = customerrors.NewBadRequestError("password is too common; choose a less predictable password")
	ErrPasswordComposition = customerrors.NewBadRequestError(
		"password must contain an uppercase letter, a lowercase letter, a number and a special character (@$!%*?&)",
	)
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

	var hasLower, hasUpper, hasDigit, hasSpecial bool
	for _, character := range password {
		switch {
		case unicode.IsLower(character):
			hasLower = true
		case unicode.IsUpper(character):
			hasUpper = true
		case unicode.IsDigit(character):
			hasDigit = true
		case strings.ContainsRune(passwordSpecialCharacters, character):
			hasSpecial = true
		}
	}
	if !hasLower || !hasUpper || !hasDigit || !hasSpecial {
		return ErrPasswordComposition
	}

	return nil
}

// Value returns the cleartext password. Callers must not persist or log it.
func (p *Password) Value() string {
	return p.value
}
