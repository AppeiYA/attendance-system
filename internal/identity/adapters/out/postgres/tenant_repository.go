package identitypostgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/AppeiYA/attendance-system/internal/identity/adapters/out/postgres/models"
	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/lib/pq"
)

const tenantColumns = `id, name, slug, status, created_at, updated_at`

const membershipColumns = `id, user_id, tenant_id, role, is_active, created_at, updated_at`

type TenantRepository struct {
	repository appdb.GlobalRepository
}

var _ identityout.TenantRepository = (*TenantRepository)(nil)

func NewTenantRepository(repository appdb.GlobalRepository) *TenantRepository {
	return &TenantRepository{repository: repository}
}

func mapTenantWriteError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		switch pqErr.Constraint {
		case "tenants_slug_key":
			return identitydomain.ErrInvalidTenantSlug
		case "memberships_user_id_tenant_id_key":
			return identityout.ErrMembershipAlreadyExists
		}
	}
	return err
}

func (r *TenantRepository) SaveTenant(ctx context.Context, tenant *identitydomain.Tenant) error {
	_, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		`INSERT INTO tenants (`+tenantColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		tenant.ID().String(),
		tenant.Name(),
		tenant.Slug(),
		string(tenant.Status()),
		tenant.CreatedAt(),
		tenant.UpdatedAt(),
	)
	return mapTenantWriteError(err)
}

func (r *TenantRepository) GetTenantByID(ctx context.Context, id uuid.UUID) (*identitydomain.Tenant, error) {
	return r.getTenant(ctx, `SELECT `+tenantColumns+` FROM tenants WHERE id = $1`, id.String())
}

func (r *TenantRepository) GetTenantBySlug(ctx context.Context, slug string) (*identitydomain.Tenant, error) {
	return r.getTenant(ctx, `SELECT `+tenantColumns+` FROM tenants WHERE slug = $1`, slug)
}

func (r *TenantRepository) getTenant(ctx context.Context, query string, arg any) (*identitydomain.Tenant, error) {
	var model models.TenantModel
	if err := r.repository.Executor(ctx).GetContext(ctx, &model, query, arg); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, identityout.ErrTenantNotFound
		}
		return nil, err
	}
	return model.ToDomain()
}

func (r *TenantRepository) SaveMembership(ctx context.Context, membership *identitydomain.Membership) error {
	_, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		`INSERT INTO memberships (`+membershipColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		membership.ID(),
		membership.UserID(),
		membership.TenantID().String(),
		string(membership.Role()),
		membership.IsActive(),
		membership.CreatedAt(),
		membership.UpdatedAt(),
	)
	return mapTenantWriteError(err)
}

func (r *TenantRepository) GetMembership(
	ctx context.Context,
	userID string,
	tenantID uuid.UUID,
) (*identitydomain.Membership, error) {
	var model models.MembershipModel
	err := r.repository.Executor(ctx).GetContext(
		ctx,
		&model,
		`SELECT `+membershipColumns+` FROM memberships WHERE user_id = $1 AND tenant_id = $2`,
		userID,
		tenantID.String(),
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, identityout.ErrMembershipNotFound
		}
		return nil, err
	}
	return model.ToDomain()
}

func (r *TenantRepository) FindMembershipByID(
	ctx context.Context,
	membershipID string,
) (*identitydomain.Membership, error) {
	var model models.MembershipModel
	if err := r.repository.Executor(ctx).GetContext(
		ctx,
		&model,
		`SELECT `+membershipColumns+` FROM memberships WHERE id = $1`,
		membershipID,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, identityout.ErrMembershipNotFound
		}
		return nil, err
	}
	return model.ToDomain()
}

type membershipWithTenantRow struct {
	models.MembershipModel
	TenantName      string    `db:"tenant_name"`
	TenantSlug      string    `db:"tenant_slug"`
	TenantStatus    string    `db:"tenant_status"`
	TenantCreatedAt time.Time `db:"tenant_created_at"`
	TenantUpdatedAt time.Time `db:"tenant_updated_at"`
}

func (r *TenantRepository) ListMembershipsForUser(
	ctx context.Context,
	userID string,
) ([]identityout.MembershipWithTenant, error) {
	var rows []membershipWithTenantRow
	err := r.repository.Executor(ctx).SelectContext(
		ctx,
		&rows,
		`SELECT m.id, m.user_id, m.tenant_id, m.role, m.is_active,
		        m.created_at, m.updated_at,
		        t.name AS tenant_name, t.slug AS tenant_slug, t.status AS tenant_status,
		        t.created_at AS tenant_created_at, t.updated_at AS tenant_updated_at
		 FROM memberships m
		 JOIN tenants t ON t.id = m.tenant_id
		 WHERE m.user_id = $1
		 ORDER BY t.name`,
		userID,
	)
	if err != nil {
		return nil, err
	}

	result := make([]identityout.MembershipWithTenant, 0, len(rows))
	for _, row := range rows {
		membership, err := row.MembershipModel.ToDomain()
		if err != nil {
			return nil, err
		}
		tenantID, err := uuid.Parse(row.TenantID)
		if err != nil {
			return nil, err
		}
		tenant, err := identitydomain.ReconstituteTenant(
			tenantID,
			row.TenantName,
			row.TenantSlug,
			row.TenantStatus,
			row.TenantCreatedAt,
			row.TenantUpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, identityout.MembershipWithTenant{
			Membership: membership,
			Tenant:     tenant,
		})
	}
	return result, nil
}
