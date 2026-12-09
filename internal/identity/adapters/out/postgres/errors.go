package identitypostgres

import (
	"errors"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	"github.com/lib/pq"
)

const uniqueViolationCode = "23505"

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && string(pqErr.Code) == uniqueViolationCode
}

// mapWriteError turns a unique constraint violation on the users email index
// into the domain-level conflict error; everything else is returned as is.
func mapUserWriteError(err error) error {
	if isUniqueViolation(err) {
		return identityout.ErrEmailAlreadyRegistered
	}
	return err
}
