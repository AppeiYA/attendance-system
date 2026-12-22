package organizationpostgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
	"github.com/lib/pq"
)

const branchColumns = `id, tenant_id, name, city, state, country_code,
	address_line1, address_line2, latitude, longitude, geofence_radius,
	geofence_mode, timezone, is_active, created_at, updated_at`

type BranchRepository struct {
	repository appdb.Repository
}

var _ organizationout.BranchRepository = (*BranchRepository)(nil)

func NewBranchRepository(repository appdb.Repository) *BranchRepository {
	return &BranchRepository{repository: repository}
}

func (r *BranchRepository) SaveBranch(ctx context.Context, branch *branchdomain.Branch) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(
		ctx,
		`INSERT INTO branches (`+branchColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
		branch.ID(),
		branch.TenantID(),
		branch.Name().Value(),
		branch.City().Value(),
		branch.State().Value(),
		branch.Country().Code(),
		branch.Address().Line1(),
		nullableBranchString(branch.Address().Line2()),
		branch.Location().Latitude(),
		branch.Location().Longitude(),
		branch.Location().GeofenceRadius(),
		branch.GeofenceMode().String(),
		branch.Timezone().Value(),
		branch.IsActive(),
		branch.CreatedAt(),
		branch.UpdatedAt(),
	)
	return mapBranchWriteError(err)
}

func (r *BranchRepository) GetBranchByID(ctx context.Context, id string) (*branchdomain.Branch, error) {
	return r.getBranch(ctx, `SELECT `+branchColumns+` FROM branches WHERE id = $1`, id)
}

func (r *BranchRepository) GetBranchByName(ctx context.Context, name string) (*branchdomain.Branch, error) {
	return r.getBranch(ctx, `SELECT `+branchColumns+` FROM branches WHERE lower(name) = lower($1)`, name)
}

func (r *BranchRepository) ListBranches(ctx context.Context, limit, offset int) ([]*branchdomain.Branch, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := executor.QueryxContext(
		ctx,
		`SELECT `+branchColumns+` FROM branches ORDER BY created_at DESC, id LIMIT $1 OFFSET $2`,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	branches := make([]*branchdomain.Branch, 0)
	for rows.Next() {
		var model branchModel
		if err := rows.StructScan(&model); err != nil {
			return nil, err
		}
		branch, err := model.toDomain()
		if err != nil {
			return nil, err
		}
		branches = append(branches, branch)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return branches, nil
}

func (r *BranchRepository) CountBranches(ctx context.Context) (int, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return 0, err
	}
	var count int
	if err := executor.GetContext(ctx, &count, `SELECT count(*) FROM branches`); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *BranchRepository) UpdateBranch(ctx context.Context, branch *branchdomain.Branch) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	result, err := executor.ExecContext(
		ctx,
		`UPDATE branches
		 SET name=$2, city=$3, state=$4, country_code=$5, address_line1=$6,
		     address_line2=$7, latitude=$8, longitude=$9, geofence_radius=$10,
		     geofence_mode=$11, timezone=$12, is_active=$13, updated_at=$14
		 WHERE id=$1`,
		branch.ID(),
		branch.Name().Value(),
		branch.City().Value(),
		branch.State().Value(),
		branch.Country().Code(),
		branch.Address().Line1(),
		nullableBranchString(branch.Address().Line2()),
		branch.Location().Latitude(),
		branch.Location().Longitude(),
		branch.Location().GeofenceRadius(),
		branch.GeofenceMode().String(),
		branch.Timezone().Value(),
		branch.IsActive(),
		branch.UpdatedAt(),
	)
	if err != nil {
		return mapBranchWriteError(err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return organizationout.ErrBranchNotFound
	}
	return nil
}

func (r *BranchRepository) getBranch(ctx context.Context, query string, arg any) (*branchdomain.Branch, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return nil, err
	}
	var model branchModel
	if err := executor.GetContext(ctx, &model, query, arg); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, organizationout.ErrBranchNotFound
		}
		return nil, err
	}
	return model.toDomain()
}

type branchModel struct {
	ID             string    `db:"id"`
	TenantID       string    `db:"tenant_id"`
	Name           string    `db:"name"`
	City           string    `db:"city"`
	State          string    `db:"state"`
	CountryCode    string    `db:"country_code"`
	AddressLine1   string    `db:"address_line1"`
	AddressLine2   *string   `db:"address_line2"`
	Latitude       float64   `db:"latitude"`
	Longitude      float64   `db:"longitude"`
	GeofenceRadius int       `db:"geofence_radius"`
	GeofenceMode   string    `db:"geofence_mode"`
	Timezone       string    `db:"timezone"`
	IsActive       bool      `db:"is_active"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

func (m branchModel) toDomain() (*branchdomain.Branch, error) {
	return branchdomain.ReconstituteBranch(
		m.ID,
		m.TenantID,
		m.Name,
		m.City,
		m.State,
		m.CountryCode,
		m.AddressLine1,
		branchStringValue(m.AddressLine2),
		m.Latitude,
		m.Longitude,
		m.GeofenceRadius,
		m.GeofenceMode,
		m.Timezone,
		m.IsActive,
		m.CreatedAt,
		m.UpdatedAt,
	)
}

func nullableBranchString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func branchStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func mapBranchWriteError(err error) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == "branches_tenant_name_lower_idx" {
		return organizationout.ErrBranchNameAlreadyExists
	}
	return customerrors.WrapInternalServerError("organization postgres: write branch", err)
}
