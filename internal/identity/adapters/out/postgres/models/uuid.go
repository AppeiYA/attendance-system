package models

import (
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
	"github.com/google/uuid"
)

func parseUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, customerrors.WrapInternalServerError("identity postgres: parse stored UUID", err)
	}
	return id, nil
}
