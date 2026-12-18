package organizationpostgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	departmentdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/departments"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
	"github.com/lib/pq"
)

const departmentColumns = `id, tenant_id, name, is_active, created_at, updated_at`

type DepartmentRepository struct {
	repository appdb.Repository
}

var _ organizationout.DepartmentRepository = (*DepartmentRepository)(nil)

func NewDepartmentRepository(repository appdb.Repository) *DepartmentRepository {
	return &DepartmentRepository{repository: repository}
}

func (r *DepartmentRepository) SaveDepartment(ctx context.Context, department *departmentdomain.Department) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(
		ctx,
		`INSERT INTO departments (`+departmentColumns+`) VALUES ($1,$2,$3,$4,$5,$6)`,
		department.ID(),
		department.TenantID(),
		department.Name().Value(),
		department.IsActive(),
		department.CreatedAt(),
		department.UpdatedAt(),
	)
	return mapDepartmentWriteError(err)
}

func (r *DepartmentRepository) GetDepartmentByID(
	ctx context.Context,
	id string,
) (*departmentdomain.Department, error) {
	return r.getDepartment(ctx, `SELECT `+departmentColumns+` FROM departments WHERE id = $1`, id)
}

func (r *DepartmentRepository) GetDepartmentByName(
	ctx context.Context,
	name string,
) (*departmentdomain.Department, error) {
	return r.getDepartment(
		ctx,
		`SELECT `+departmentColumns+` FROM departments WHERE lower(name) = lower($1)`,
		name,
	)
}

func (r *DepartmentRepository) ListDepartments(
	ctx context.Context,
	limit, offset int,
) ([]*departmentdomain.Department, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := executor.QueryxContext(
		ctx,
		`SELECT `+departmentColumns+` FROM departments ORDER BY created_at DESC, id LIMIT $1 OFFSET $2`,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	departments := make([]*departmentdomain.Department, 0)
	for rows.Next() {
		var model departmentModel
		if err := rows.StructScan(&model); err != nil {
			return nil, err
		}
		department, err := model.toDomain()
		if err != nil {
			return nil, err
		}
		departments = append(departments, department)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return departments, nil
}

func (r *DepartmentRepository) CountDepartments(ctx context.Context) (int, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return 0, err
	}
	var count int
	if err := executor.GetContext(ctx, &count, `SELECT count(*) FROM departments`); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *DepartmentRepository) UpdateDepartment(
	ctx context.Context,
	department *departmentdomain.Department,
) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	result, err := executor.ExecContext(
		ctx,
		`UPDATE departments SET name=$2, is_active=$3, updated_at=$4 WHERE id=$1`,
		department.ID(),
		department.Name().Value(),
		department.IsActive(),
		department.UpdatedAt(),
	)
	if err != nil {
		return mapDepartmentWriteError(err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return organizationout.ErrDepartmentNotFound
	}
	return nil
}

func (r *DepartmentRepository) getDepartment(
	ctx context.Context,
	query string,
	arg any,
) (*departmentdomain.Department, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return nil, err
	}
	var model departmentModel
	if err := executor.GetContext(ctx, &model, query, arg); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, organizationout.ErrDepartmentNotFound
		}
		return nil, err
	}
	return model.toDomain()
}

type departmentModel struct {
	ID        string    `db:"id"`
	TenantID  string    `db:"tenant_id"`
	Name      string    `db:"name"`
	IsActive  bool      `db:"is_active"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (m departmentModel) toDomain() (*departmentdomain.Department, error) {
	name, err := departmentdomain.NewDepartmentName(m.Name)
	if err != nil {
		return nil, err
	}
	department, err := departmentdomain.NewDepartment(
		m.ID,
		m.TenantID,
		name,
		m.IsActive,
		m.CreatedAt,
		m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return department, nil
}

func mapDepartmentWriteError(err error) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == "departments_tenant_name_lower_idx" {
		return organizationout.ErrDepartmentNameAlreadyExists
	}
	return customerrors.WrapInternalServerError("organization postgres: write department", err)
}
