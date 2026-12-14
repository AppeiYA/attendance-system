package shareddomain

import (
	"time"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

type Timezone struct {
	name     string
	location *time.Location
}

var ErrInvalidTimezone = customerrors.NewBadRequestError("Invalid timezone")

// NewTimezone validates name against the IANA timezone database.
func NewTimezone(name string) (*Timezone, error) {
	if name == "" || name == time.Local.String() {
		return nil, ErrInvalidTimezone
	}

	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, ErrInvalidTimezone
	}

	return &Timezone{name: name, location: location}, nil
}

func (t *Timezone) Value() string {
	if t == nil {
		return ""
	}
	return t.name
}

func (t *Timezone) TimeLocation() *time.Location {
	if t == nil {
		return nil
	}
	return t.location
}

func (t *Timezone) IsZero() bool {
	return t == nil || t.name == ""
}

func (t *Timezone) Equals(other *Timezone) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.name == other.name
}
