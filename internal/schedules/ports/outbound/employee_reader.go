package schedulesout

import "context"

// EmployeeReader fetches the minimal employee information needed by the
// scheduling domain from the Employee Management boundary.
//
// The scheduling domain must not import the employee domain package. This
// narrow interface carries only what scheduling use cases actually need:
// confirmation that an employee exists and belongs to the same tenant.
type EmployeeReader interface {
	// EmployeeExistsInTenant reports whether an employee with the given
	// employeeID belongs to tenantID. It returns ErrEmployeeNotFound when the
	// employee does not exist within that tenant.
	EmployeeExistsInTenant(ctx context.Context, tenantID, employeeID string) error
}
