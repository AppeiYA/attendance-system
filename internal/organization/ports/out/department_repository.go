package organizationout

import (
	"context"

	departmentdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/departments"
)

// DepartmentRepository persists departments. Implementations run inside the
// ambient tenant-scoped transaction, so the tenant is never passed as an
// argument.
type DepartmentRepository interface {
	SaveDepartment(ctx context.Context, department *departmentdomain.Department) error
	GetDepartmentByID(ctx context.Context, id string) (*departmentdomain.Department, error)
	GetDepartmentByName(ctx context.Context, name string) (*departmentdomain.Department, error)
	// ListDepartments returns one page of departments. Callers pass an already
	// normalized limit/offset and use CountDepartments for the total.
	ListDepartments(ctx context.Context, limit, offset int) ([]*departmentdomain.Department, error)
	CountDepartments(ctx context.Context) (int, error)
	UpdateDepartment(ctx context.Context, department *departmentdomain.Department) error
}
