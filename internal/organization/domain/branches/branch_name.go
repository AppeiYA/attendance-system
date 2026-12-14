package branchdomain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidBranchName = customerrors.NewBadRequestError("Invalid branch name")
	ErrBranchNameTooLong  = customerrors.NewBadRequestError("Branch name is too long (max 200 characters)")
)

type BranchName struct {
	value string
}

func NewBranchName(value string) (*BranchName, error) {
	if value == "" {
		return nil, ErrInvalidBranchName
	}

	if len(value) > 200 {
		return nil, ErrBranchNameTooLong
	}

	return &BranchName{value: value}, nil
}

func (bn *BranchName) Value() string {
	if bn == nil {
		return ""
	}
	return bn.value
}