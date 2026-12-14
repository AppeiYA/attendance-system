package branchdomain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidBranchState = customerrors.NewBadRequestError("Invalid branch state")
	ErrBranchStateTooLong     = customerrors.NewBadRequestError("Branch state is too long")
)

type BranchState struct {
	value string
}

func NewBranchState(value string) (*BranchState, error) {
	if value == "" {
		return nil, ErrInvalidBranchState
	}
	if len(value) > 50 {
		return nil, ErrBranchStateTooLong
	}
	return &BranchState{
		value: value,
	}, nil
}

func (bs *BranchState) Value() string {
	if bs == nil {
		return ""
	}
	return bs.value
}