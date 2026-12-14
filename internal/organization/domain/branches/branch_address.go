package branchdomain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidBranchAddress = customerrors.NewBadRequestError("Invalid branch address")
	ErrBranchAddressTooLong     = customerrors.NewBadRequestError("Branch address is too long")
)

type BranchAddress struct {
	line1 string
	line2 string
}

func NewBranchAddress(line1, line2 string) (*BranchAddress, error) {
	if line1 == "" {
		return nil, ErrInvalidBranchAddress
	}
	if len(line1) > 150 || len(line2) > 150 {
		return nil, ErrBranchAddressTooLong
	}
	return &BranchAddress{
		line1: line1,
		line2: line2,
	}, nil
}

func (ba *BranchAddress) Line1() string {
	return ba.line1
}

func (ba *BranchAddress) Line2() string {
	return ba.line2
}