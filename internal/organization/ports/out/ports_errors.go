package organizationout

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrTenantContextRequired = customerrors.NewForbiddenError("tenant context is required")

	ErrBranchNotFound     = customerrors.NewNotFoundError("branch not found")
	ErrDepartmentNotFound = customerrors.NewNotFoundError("department not found")

	ErrBranchNameAlreadyExists = customerrors.NewConflictError(
		"a branch with this name already exists",
	)
	ErrDepartmentNameAlreadyExists = customerrors.NewConflictError(
		"a department with this name already exists",
	)
)
