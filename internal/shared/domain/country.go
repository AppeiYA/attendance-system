package shareddomain

import (
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

type Country struct {
	code string
	name string
}

var ErrInvalidCountry = customerrors.NewBadRequestError("Invalid country")

// NewCountry validates an ISO 3166-1 alpha-2 code and normalizes it to uppercase.
func NewCountry(code string) (*Country, error) {
	code = strings.ToUpper(code)
	if len(code) != 2 {
		return nil, ErrInvalidCountry
	}

	region, err := language.ParseRegion(code)
	if err != nil || !region.IsCountry() || region.Canonicalize().String() != code {
		return nil, ErrInvalidCountry
	}

	return &Country{
		code: code,
		name: display.Regions(language.English).Name(region),
	}, nil
}

func (c *Country) Code() string {
	if c == nil {
		return ""
	}
	return c.code
}

func (c *Country) Name() string {
	if c == nil {
		return ""
	}
	return c.name
}

func (c *Country) IsZero() bool {
	return c == nil || c.code == ""
}

func (c *Country) Equals(other *Country) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.code == other.code
}