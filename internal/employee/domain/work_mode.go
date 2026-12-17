package domain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidWorkMode = customerrors.NewBadRequestError("Invalid work mode")
)

type WorkMode string

const (
	WorkModeOffice WorkMode = "OFFICE"
	WorkModeRemote WorkMode = "REMOTE"
	WorkModeHybrid WorkMode = "HYBRID"
	WorkModeField  WorkMode = "FIELD"
)

func (w WorkMode) IsValid() bool {
	switch w {
	case WorkModeOffice, WorkModeRemote, WorkModeHybrid, WorkModeField:
		return true
	}
	return false
}

func (w WorkMode) String() string {
	return string(w)
}

func ParseWorkMode(value string) (WorkMode, error) {
	workMode := WorkMode(value)

	switch workMode {
	case WorkModeOffice, WorkModeRemote, WorkModeHybrid, WorkModeField:
		return workMode, nil
	default:
		return "", ErrInvalidWorkMode
	}
}
