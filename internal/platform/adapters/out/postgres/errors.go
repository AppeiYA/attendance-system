// Package platformpostgres persists platform users and audit rows.
package platformpostgres

import (
	"errors"

	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	"github.com/lib/pq"
)

const uniqueViolationCode = "23505"

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && string(pqErr.Code) == uniqueViolationCode
}

func mapUserWriteError(err error) error {
	if isUniqueViolation(err) {
		return platformout.ErrPlatformEmailAlreadyRegistered
	}
	return err
}
