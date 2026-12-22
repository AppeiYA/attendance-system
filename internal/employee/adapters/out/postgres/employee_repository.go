package employeepostgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
	"github.com/lib/pq"
)

const employeeColumns = `id, tenant_id, membership_id, branch_id, department_id,
	manager_id, employee_code, job_title, employment_type, employment_start_date,
	work_mode, status, created_at, updated_at`

type EmployeeRepository struct {
	repository appdb.Repository
}

var _ employeeout.EmployeeRepository = (*EmployeeRepository)(nil)

func NewEmployeeRepository(repository appdb.Repository) *EmployeeRepository {
	return &EmployeeRepository{repository: repository}
}

func (r *EmployeeRepository) Save(ctx context.Context, employee *employeedomain.Employee) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(
		ctx,
		`INSERT INTO employees (`+employeeColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		employee.ID(),
		employee.TenantID(),
		employee.MembershipID(),
		nullableEmployeeString(employee.BranchID()),
		nullableEmployeeString(employee.DepartmentID()),
		nullableEmployeeString(employee.ManagerID()),
		employee.EmployeeCode().Value(),
		employee.JobTitle().Value(),
		employee.EmploymentType().String(),
		employee.EmploymentStartDate(),
		employee.WorkMode().String(),
		employee.Status().String(),
		employee.CreatedAt(),
		employee.UpdatedAt(),
	)
	return mapEmployeeWriteError(err)
}

func (r *EmployeeRepository) FindByID(
	ctx context.Context,
	tenantID, employeeID string,
) (*employeedomain.Employee, error) {
	return r.getEmployee(ctx, `SELECT `+employeeColumns+`
		FROM employees WHERE tenant_id = $1 AND id = $2`, tenantID, employeeID)
}

func (r *EmployeeRepository) FindByMembershipID(
	ctx context.Context,
	tenantID, membershipID string,
) (*employeedomain.Employee, error) {
	return r.getEmployee(ctx, `SELECT `+employeeColumns+`
		FROM employees WHERE tenant_id = $1 AND membership_id = $2`, tenantID, membershipID)
}

func (r *EmployeeRepository) FindByEmployeeCode(
	ctx context.Context,
	tenantID, employeeCode string,
) (*employeedomain.Employee, error) {
	return r.getEmployee(ctx, `SELECT `+employeeColumns+`
		FROM employees WHERE tenant_id = $1 AND lower(employee_code) = lower($2)`,
		tenantID, employeeCode)
}

func (r *EmployeeRepository) FindByEmail(
	ctx context.Context,
	tenantID, email string,
) (*employeedomain.Employee, error) {
	return r.getEmployee(ctx, `SELECT `+qualifiedEmployeeColumns+`
		FROM employees e
		WHERE e.tenant_id = $1 AND (
			EXISTS (
				SELECT 1 FROM employee_invitations i
				WHERE i.tenant_id = e.tenant_id
				  AND i.membership_id = e.membership_id
				  AND lower(i.email) = lower($2)
				  AND (
					(i.status IN ('PENDING', 'DELIVERED') AND i.expires_at > now())
					OR i.status = 'ACCEPTED'
				  )
			)
			OR EXISTS (
				SELECT 1 FROM memberships m
				JOIN users u ON u.id = m.user_id
				WHERE m.tenant_id = e.tenant_id
				  AND m.id = e.membership_id
				  AND lower(u.email) = lower($2)
			)
		)
		ORDER BY e.created_at DESC, e.id
		LIMIT 1`, tenantID, email)
}

func (r *EmployeeRepository) Update(ctx context.Context, employee *employeedomain.Employee) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	result, err := executor.ExecContext(ctx, `UPDATE employees
		SET branch_id=$3, department_id=$4, manager_id=$5, employee_code=$6,
		    job_title=$7, employment_type=$8, employment_start_date=$9,
		    work_mode=$10, status=$11, updated_at=$12
		WHERE tenant_id=$1 AND id=$2`,
		employee.TenantID(),
		employee.ID(),
		nullableEmployeeString(employee.BranchID()),
		nullableEmployeeString(employee.DepartmentID()),
		nullableEmployeeString(employee.ManagerID()),
		employee.EmployeeCode().Value(),
		employee.JobTitle().Value(),
		employee.EmploymentType().String(),
		employee.EmploymentStartDate(),
		employee.WorkMode().String(),
		employee.Status().String(),
		employee.UpdatedAt(),
	)
	if err != nil {
		return mapEmployeeWriteError(err)
	}
	return employeeEnsureRowAffected(result)
}

func (r *EmployeeRepository) ListByTenantID(
	ctx context.Context,
	tenantID string,
	filter employeeout.EmployeeFilter,
	limit, offset int,
) ([]*employeedomain.Employee, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return nil, err
	}
	where, args := employeeFilterSQL(tenantID, filter)
	args = append(args, limit, offset)
	query := fmt.Sprintf(`SELECT %s FROM employees WHERE %s
		ORDER BY created_at DESC, id LIMIT $%d OFFSET $%d`,
		employeeColumns, where, len(args)-1, len(args))
	var models []employeeModel
	if err := executor.SelectContext(ctx, &models, query, args...); err != nil {
		return nil, err
	}
	employees := make([]*employeedomain.Employee, 0, len(models))
	for _, model := range models {
		employee, err := model.toDomain()
		if err != nil {
			return nil, err
		}
		employees = append(employees, employee)
	}
	return employees, nil
}

func (r *EmployeeRepository) CountByTenantID(
	ctx context.Context,
	tenantID string,
	filter employeeout.EmployeeFilter,
) (int, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return 0, err
	}
	where, args := employeeFilterSQL(tenantID, filter)
	var count int
	if err := executor.GetContext(ctx, &count,
		`SELECT count(*) FROM employees WHERE `+where, args...); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *EmployeeRepository) getEmployee(
	ctx context.Context,
	query string,
	args ...any,
) (*employeedomain.Employee, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return nil, err
	}
	var model employeeModel
	if err := executor.GetContext(ctx, &model, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, employeeout.ErrEmployeeNotFound
		}
		return nil, err
	}
	return model.toDomain()
}

type employeeModel struct {
	ID                  string    `db:"id"`
	TenantID            string    `db:"tenant_id"`
	MembershipID        string    `db:"membership_id"`
	BranchID            *string   `db:"branch_id"`
	DepartmentID        *string   `db:"department_id"`
	ManagerID           *string   `db:"manager_id"`
	EmployeeCode        string    `db:"employee_code"`
	JobTitle            string    `db:"job_title"`
	EmploymentType      string    `db:"employment_type"`
	EmploymentStartDate time.Time `db:"employment_start_date"`
	WorkMode            string    `db:"work_mode"`
	Status              string    `db:"status"`
	CreatedAt           time.Time `db:"created_at"`
	UpdatedAt           time.Time `db:"updated_at"`
}

func (m employeeModel) toDomain() (*employeedomain.Employee, error) {
	return employeedomain.ReconstituteEmployee(
		m.ID,
		m.TenantID,
		m.MembershipID,
		employeeStringValue(m.BranchID),
		employeeStringValue(m.DepartmentID),
		employeeStringValue(m.ManagerID),
		m.EmployeeCode,
		m.JobTitle,
		m.EmploymentType,
		m.EmploymentStartDate,
		m.WorkMode,
		m.Status,
		m.CreatedAt,
		m.UpdatedAt,
	)
}

func employeeFilterSQL(tenantID string, filter employeeout.EmployeeFilter) (string, []any) {
	clauses := []string{"tenant_id = $1"}
	args := []any{tenantID}
	if filter.Status != "" {
		args = append(args, filter.Status.String())
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.BranchID != "" {
		args = append(args, filter.BranchID)
		clauses = append(clauses, fmt.Sprintf("branch_id = $%d", len(args)))
	}
	if filter.DepartmentID != "" {
		args = append(args, filter.DepartmentID)
		clauses = append(clauses, fmt.Sprintf("department_id = $%d", len(args)))
	}
	where := clauses[0]
	for _, clause := range clauses[1:] {
		where += " AND " + clause
	}
	return where, args
}

const qualifiedEmployeeColumns = `e.id, e.tenant_id, e.membership_id, e.branch_id, e.department_id,
		e.manager_id, e.employee_code, e.job_title, e.employment_type,
		e.employment_start_date, e.work_mode, e.status, e.created_at, e.updated_at`

func nullableEmployeeString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func employeeStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func employeeEnsureRowAffected(result sql.Result) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return employeeout.ErrEmployeeNotFound
	}
	return nil
}

func mapEmployeeWriteError(err error) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" &&
		pqErr.Constraint == "employees_tenant_employee_code_lower_idx" {
		return employeedomain.ErrEmployeeCodeAlreadyExists
	}
	return customerrors.WrapInternalServerError("employee postgres: write employee", err)
}
