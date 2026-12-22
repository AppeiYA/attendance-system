package identityout

import (
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrUserNotFound = customerrors.NewNotFoundError("user not found")

	ErrTenantNotFound     = customerrors.NewNotFoundError("tenant not found")
	ErrMembershipNotFound = customerrors.NewNotFoundError("membership not found")

	ErrTokenNotFound = customerrors.NewBadRequestError("invalid or expired token")

	ErrRefreshSessionNotFound = customerrors.NewUnauthorizedError("refresh session not found")
	ErrRefreshSessionRevoked  = customerrors.NewUnauthorizedError("refresh session revoked")
	ErrRefreshSessionReused   = customerrors.NewUnauthorizedError("refresh token reuse detected")
	ErrRefreshSessionStore    = customerrors.NewInternalServerError("refresh session store unavailable")

	ErrEmailAlreadyRegistered  = customerrors.NewConflictError("an account with this email already exists")
	ErrMembershipAlreadyExists = customerrors.NewConflictError("user already belongs to this tenant")
	ErrInvalidCredentials      = customerrors.NewUnauthorizedError("invalid email or password")
	ErrEmailNotVerified        = customerrors.NewForbiddenError("email address is not verified")
	ErrInactiveAccount         = customerrors.NewUnauthorizedError("account is inactive")
)
