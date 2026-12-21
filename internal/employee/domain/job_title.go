package domain

import (
	"strings"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidJobTitle = customerrors.NewBadRequestError("Invalid job title: cannot be empty or greater than 100 characters")
)

type JobTitle struct {
	value string
}

func NewJobTitle(value string) (*JobTitle, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || len(trimmed) > 100 {
		return nil, ErrInvalidJobTitle
	}

	return &JobTitle{value: trimmed}, nil
}

func (j *JobTitle) Value() string {
	if j == nil {
		return ""
	}
	return j.value
}

func (j *JobTitle) IsZero() bool {
	return j == nil || j.value == ""
}

func (j *JobTitle) Equals(other *JobTitle) bool {
	if j == nil || other == nil {
		return j == other
	}
	return j.value == other.value
}
