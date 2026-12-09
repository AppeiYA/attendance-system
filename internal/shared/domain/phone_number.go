package shareddomain

import (
	"regexp"
	"strings"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidPhoneNumber = customerrors.NewBadRequestError("invalid phone number")
)

var (
	countryCodePattern      = regexp.MustCompile(`^[1-9][0-9]{0,2}$`)
	subscriberNumberPattern = regexp.MustCompile(`^[0-9]{4,14}$`)
)

// PhoneNumber is an E.164 phone number split into its country calling code and
// national number, e.g. code "234" and number "8012345678" for +2348012345678.
type PhoneNumber struct {
	code   string
	number string
}

// NewPhoneNumber validates a country calling code and national number. The code
// may be given with or without the leading "+" (so both "234" and "+234" are
// accepted). Common separators such as spaces, dashes, dots and parentheses are
// ignored. The combined number must be between 8 and 15 digits, per E.164.
func NewPhoneNumber(code, number string) (*PhoneNumber, error) {
	code = strings.TrimPrefix(normalizePhonePart(code), "+")
	number = normalizePhonePart(number)

	if !countryCodePattern.MatchString(code) || !subscriberNumberPattern.MatchString(number) {
		return nil, ErrInvalidPhoneNumber
	}

	if total := len(code) + len(number); total < 8 || total > 15 {
		return nil, ErrInvalidPhoneNumber
	}

	return &PhoneNumber{code: code, number: number}, nil
}

// NewPhoneNumberFromE164 parses a single E.164 string such as "+2348012345678".
// The country calling code and national number are split heuristically: there
// is no universal way to know where one ends without a numbering plan, so the
// longest valid country code is chosen. Value() always round-trips the input.
func NewPhoneNumberFromE164(value string) (*PhoneNumber, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, ErrInvalidPhoneNumber
	}
	if !strings.HasPrefix(value, "+") {
		return nil, ErrInvalidPhoneNumber
	}

	digits := normalizePhonePart(strings.TrimPrefix(value, "+"))
	if digits == "" || strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return nil, ErrInvalidPhoneNumber
	}

	for codeLength := 3; codeLength >= 1; codeLength-- {
		if len(digits) <= codeLength {
			continue
		}
		code := digits[:codeLength]
		number := digits[codeLength:]
		if phone, err := NewPhoneNumber(code, number); err == nil {
			return phone, nil
		}
	}

	return nil, ErrInvalidPhoneNumber
}

// NewOptionalPhoneNumber parses an optional E.164 string. An empty value is
// represented as a nil phone number so callers can distinguish "not supplied"
// from "invalid".
func NewOptionalPhoneNumber(value string) (*PhoneNumber, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	return NewPhoneNumberFromE164(value)
}

// normalizePhonePart removes common separators so that formatting differences
// do not affect validation.
func normalizePhonePart(value string) string {
	replacer := strings.NewReplacer(
		" ", "",
		"-", "",
		"(", "",
		")", "",
		".", "",
	)
	return replacer.Replace(strings.TrimSpace(value))
}

// CountryCode returns the country calling code without a leading "+".
func (p *PhoneNumber) CountryCode() string {
	if p == nil {
		return ""
	}
	return p.code
}

// Number returns the national significant number without separators.
func (p *PhoneNumber) Number() string {
	if p == nil {
		return ""
	}
	return p.number
}

// Value returns the number in canonical E.164 format, e.g. "+2348012345678".
func (p *PhoneNumber) Value() string {
	if p == nil {
		return ""
	}
	return "+" + p.code + p.number
}

func (p *PhoneNumber) String() string {
	return p.Value()
}

func (p *PhoneNumber) IsZero() bool {
	return p == nil || (p.code == "" && p.number == "")
}

func (p *PhoneNumber) Equals(other *PhoneNumber) bool {
	if p == nil || other == nil {
		return p == other
	}
	return p.code == other.code && p.number == other.number
}
