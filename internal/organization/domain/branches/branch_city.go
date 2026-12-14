package branchdomain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidBranchCity = customerrors.NewBadRequestError("Invalid branch city")
	ErrBranchCityTooLong     = customerrors.NewBadRequestError("Branch city is too long")
)

type BranchCity struct {
	value string
}

func NewBranchCity(value string) (*BranchCity, error) {
	if value == "" {
		return nil, ErrInvalidBranchCity
	}
	if len(value) > 100 {
		return nil, ErrBranchCityTooLong
	}
	return &BranchCity{
		value: value,
	}, nil
}

func (bc *BranchCity) Value() string {
	if bc == nil {
		return ""
	}
	return bc.value
}