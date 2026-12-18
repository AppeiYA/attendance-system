// Package customerrors defines application errors that carry the HTTP status
// code the transport layer should return.
package customerrors

import (
	"fmt"
	"net/http"
)

type CustomError struct {
	Message string
	Code    int
	context string
	cause   error
}

func (e *CustomError) Error() string {
	if e.context != "" && e.cause != nil {
		return fmt.Sprintf("%s: %v", e.context, e.cause)
	}
	return e.Message
}

func (e *CustomError) Unwrap() error {
	return e.cause
}

func NewCustomError(message string, code int) *CustomError {
	return &CustomError{
		Message: message,
		Code:    code,
	}
}

// WrapInternalServerError preserves the underlying cause for errors.Is and
// errors.As while exposing only a generic message through HTTP error handling.
func WrapInternalServerError(context string, cause error) *CustomError {
	return &CustomError{
		Message: "internal server error",
		Code:    http.StatusInternalServerError,
		context: context,
		cause:   cause,
	}
}

// ─────────────────────────────────────────────────────────────
// Generic HTTP errors
// ─────────────────────────────────────────────────────────────

func NewNotFoundError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusNotFound,
	}
}

func NewBadRequestError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusBadRequest,
	}
}

func NewInternalServerError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusInternalServerError,
	}
}

func NewUnauthorizedError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusUnauthorized,
	}
}

func NewForbiddenError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

func NewConflictError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusConflict,
	}
}

func NewMethodNotAllowedError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusMethodNotAllowed,
	}
}

func NewRequestEntityTooLargeError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusRequestEntityTooLarge,
	}
}

func NewUnsupportedMediaTypeError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusUnsupportedMediaType,
	}
}

func NewUnprocessableEntityError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusUnprocessableEntity,
	}
}

func NewTooManyRequestsError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusTooManyRequests,
	}
}

func NewServiceUnavailableError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusServiceUnavailable,
	}
}

func NewPaymentRequiredError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusPaymentRequired,
	}
}

func NewPreconditionFailedError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusPreconditionFailed,
	}
}

// ─────────────────────────────────────────────────────────────
// Authentication and account errors
// ─────────────────────────────────────────────────────────────

func NewInvalidCredentialsError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusUnauthorized,
	}
}

func NewSessionExpiredError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusUnauthorized,
	}
}

func NewEmailNotVerifiedError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

func NewAccountLockedError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusLocked,
	}
}

func NewEmailAlreadyRegisteredError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusConflict,
	}
}

// ─────────────────────────────────────────────────────────────
// Multi-tenant errors
// ─────────────────────────────────────────────────────────────

// NewTenantRequiredError is returned when a request needs a tenant context
// (from a path parameter, header, or token claim) but none was supplied.
func NewTenantRequiredError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusBadRequest,
	}
}

// NewInvalidTenantError is returned when the supplied tenant identifier is
// malformed or cannot be resolved.
func NewInvalidTenantError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusBadRequest,
	}
}

func NewTenantNotFoundError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusNotFound,
	}
}

func NewTenantAlreadyExistsError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusConflict,
	}
}

// NewTenantInactiveError is returned for a disabled tenant that may no longer
// be used, while its data is retained.
func NewTenantInactiveError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

func NewTenantSuspendedError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

// NewTenantAccessDeniedError is returned when the caller belongs to a tenant
// but is not allowed to act within it.
func NewTenantAccessDeniedError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

// NewTenantMismatchError is returned when a resource belongs to a different
// tenant than the one resolved for the request. It protects against
// cross-tenant data access.
func NewTenantMismatchError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

// NewTenantQuotaExceededError is returned when a tenant has reached a
// provisioned limit such as members, branches, or storage.
func NewTenantQuotaExceededError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusTooManyRequests,
	}
}

func NewTenantProvisioningFailedError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusInternalServerError,
	}
}

func NewSubscriptionExpiredError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusPaymentRequired,
	}
}

func NewPlanLimitExceededError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

func NewFeatureNotAvailableError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

func NewMembershipRequiredError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

func NewNotAMemberError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

// NewLastOwnerRemovalError is returned when an operation would leave a tenant
// without any active owner or administrator.
func NewLastOwnerRemovalError(message string) *CustomError {
	return &CustomError{
		Message: message,
		Code:    http.StatusConflict,
	}
}
