package employeeout

import (
	"context"

	"github.com/AppeiYA/attendance-system/internal/employee/domain"
)

// EmployeeFilter carries the optional predicates for listing employees.
// A zero-value filter matches all employees (no filtering applied).
// Status, BranchID, and DepartmentID may each be set independently.
type EmployeeFilter struct {
	// Status restricts results to employees in this status.
	// A zero value ("") means no status filter.
	Status domain.EmployeeStatus

	// BranchID restricts results to employees assigned to this branch.
	// An empty string means no branch filter.
	BranchID string

	// DepartmentID restricts results to employees assigned to this department.
	// An empty string means no department filter.
	DepartmentID string
}

// EmployeeRepository persists and retrieves employee aggregates.
type EmployeeRepository interface {
	// Save stores a new employee.
	Save(ctx context.Context, employee *domain.Employee) error

	// FindByID returns the employee with the given ID inside tenantID, or an
	// error if no matching row exists.
	FindByID(ctx context.Context, tenantID, employeeID string) (*domain.Employee, error)

	// FindByMembershipID returns the employee whose membership matches
	// membershipID inside tenantID, or an error if no matching row exists.
	FindByMembershipID(ctx context.Context, tenantID, membershipID string) (*domain.Employee, error)

	// FindByEmployeeCode returns the employee whose code matches
	// employeeCode inside tenantID, or an error if no matching row exists.
	FindByEmployeeCode(ctx context.Context, tenantID, employeeCode string) (*domain.Employee, error)

	// FindByEmail returns the employee associated with email inside tenantID,
	// or an error if no matching row exists. Email resolution is
	// case-insensitive and covers both pending invitations and accepted
	// employees.
	FindByEmail(ctx context.Context, tenantID, email string) (*domain.Employee, error)

	// Update persists mutations to an existing employee.
	Update(ctx context.Context, employee *domain.Employee) error

	// ListByTenantID returns one page of employees belonging to tenantID,
	// restricted by filter. limit and offset must already be normalized by the
	// caller (see EmployeeFilter). Pair with CountByTenantID to get the total.
	ListByTenantID(ctx context.Context, tenantID string, filter EmployeeFilter, limit, offset int) ([]*domain.Employee, error)

	// CountByTenantID returns the total number of employees matching filter
	// inside tenantID. It is used alongside ListByTenantID to build
	// pagination metadata.
	CountByTenantID(ctx context.Context, tenantID string, filter EmployeeFilter) (int, error)
}
