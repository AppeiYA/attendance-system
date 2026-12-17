package employeeout

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrTenantContextRequired = customerrors.NewForbiddenError("tenant context is required")
	ErrTenantMismatch        = customerrors.NewForbiddenError("tenant context does not match the requested tenant")

	ErrEmployeeNotFound   = customerrors.NewNotFoundError("employee not found")
	ErrInvitationNotFound = customerrors.NewNotFoundError("invitation not found")

	// ErrInvitationTokenNotFound deliberately does not distinguish unknown,
	// expired and already-consumed invitation tokens.
	ErrInvitationTokenNotFound = customerrors.NewBadRequestError("invalid or expired invitation token")

	ErrInviterNotAuthorized = customerrors.NewForbiddenError("membership is not allowed to invite employees")

	ErrAccountProvisioningNotConfigured = customerrors.NewInternalServerError("invitation account provisioning is not configured")
)
