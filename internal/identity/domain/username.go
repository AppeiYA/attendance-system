package domain

import (
	"strings"
	"unicode"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrUsernameTooShort = func(nameType UsernameType) error {
		return customerrors.NewBadRequestError(string(nameType) + " is too short")
	}
	ErrUsernameTooLong = func(nameType UsernameType) error {
		return customerrors.NewBadRequestError(string(nameType) + " is too long")
	}
	ErrInvalidUsername = func(nameType UsernameType) error {
		return customerrors.NewBadRequestError("invalid " + string(nameType))
	}
)

const (
	minUsernameLength = 2
	maxUsernameLength = 100
)

// Username is a validated first or last name. The name type is part of the
// value object so error messages can name the offending field.
type Username struct {
	value string
}

func NewUsername(value string, nameType UsernameType) (*Username, error) {
	value = strings.TrimSpace(value)
	if !nameType.isValid() {
		return nil, ErrInvalidUsername(nameType)
	}
	if len([]rune(value)) < minUsernameLength {
		return nil, ErrUsernameTooShort(nameType)
	}
	if len([]rune(value)) > maxUsernameLength {
		return nil, ErrUsernameTooLong(nameType)
	}
	if strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return nil, ErrInvalidUsername(nameType)
	}
	return &Username{value: value}, nil
}

func (u *Username) Value() string {
	if u == nil {
		return ""
	}
	return u.value
}
