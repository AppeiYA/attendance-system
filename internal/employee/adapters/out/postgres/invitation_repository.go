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
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

const invitationColumns = `id, tenant_id, membership_id, invited_by, email,
	token_hash, status, expires_at, accepted_at, revoked_at, created_at, updated_at`

type InvitationRepository struct {
	repository       appdb.Repository
	globalRepository appdb.GlobalRepository
}

var _ employeeout.EmployeeInvitationRepository = (*InvitationRepository)(nil)

func NewInvitationRepository(
	repository appdb.Repository,
	globalRepository appdb.GlobalRepository,
) *InvitationRepository {
	return &InvitationRepository{
		repository:       repository,
		globalRepository: globalRepository,
	}
}

func (r *InvitationRepository) Save(
	ctx context.Context,
	invitation *employeedomain.Invitation,
) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(
		ctx,
		`INSERT INTO employee_invitations (`+invitationColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		invitation.ID(),
		invitation.TenantID(),
		invitation.MembershipID(),
		invitation.InvitedBy(),
		invitation.InvitedEmail().Value(),
		invitation.TokenHash().Value(),
		invitation.Status().String(),
		invitation.ExpiresAt(),
		invitation.AcceptedAt(),
		invitation.RevokedAt(),
		invitation.CreatedAt(),
		invitation.UpdatedAt(),
	)
	return mapInvitationWriteError(err)
}

func (r *InvitationRepository) ExpirePendingByEmail(
	ctx context.Context,
	tenantID, email string,
	now time.Time,
) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(ctx, `UPDATE employee_invitations
		SET status = 'EXPIRED', updated_at = $3
		WHERE tenant_id = $1 AND lower(email) = lower($2)
		  AND status IN ('PENDING', 'DELIVERED') AND expires_at <= $3`,
		tenantID, email, now.UTC())
	return mapInvitationWriteError(err)
}

func (r *InvitationRepository) FindByID(
	ctx context.Context,
	tenantID, invitationID string,
) (*employeedomain.Invitation, error) {
	return r.getInvitation(ctx, `SELECT `+invitationColumns+`
		FROM employee_invitations WHERE tenant_id = $1 AND id = $2`,
		tenantID, invitationID)
}

func (r *InvitationRepository) FindByTokenHash(
	ctx context.Context,
	tokenHash string,
) (*employeedomain.Invitation, error) {
	if executor := r.globalRepository.Executor(ctx); executor != nil {
		if tx, ok := executor.(*sqlx.Tx); ok {
			return r.findByTokenHash(ctx, tx, tokenHash)
		}
	}

	// set_config is transaction-local, so bootstrap lookups still need their own transaction.
	tx, err := r.globalRepository.Pool().BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	invitation, err := r.findByTokenHash(ctx, tx, tokenHash)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return invitation, nil
}

func (r *InvitationRepository) findByTokenHash(
	ctx context.Context,
	executor appdb.Executor,
	tokenHash string,
) (*employeedomain.Invitation, error) {
	if _, err := executor.ExecContext(ctx,
		`SELECT set_config('app.invitation_token_hash', $1, true)`, tokenHash); err != nil {
		return nil, err
	}
	var model invitationModel
	if err := executor.GetContext(ctx, &model,
		`SELECT `+invitationColumns+` FROM employee_invitations WHERE token_hash = $1`,
		tokenHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, employeeout.ErrInvitationNotFound
		}
		return nil, err
	}
	invitation, err := model.toDomain()
	if err != nil {
		return nil, err
	}
	return invitation, nil
}

func (r *InvitationRepository) Update(
	ctx context.Context,
	invitation *employeedomain.Invitation,
) error {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	result, err := executor.ExecContext(ctx, `UPDATE employee_invitations
		SET invited_by=$3, email=$4, token_hash=$5, status=$6, expires_at=$7,
		    accepted_at=$8, revoked_at=$9, updated_at=$10
		WHERE tenant_id=$1 AND id=$2`,
		invitation.TenantID(),
		invitation.ID(),
		invitation.InvitedBy(),
		invitation.InvitedEmail().Value(),
		invitation.TokenHash().Value(),
		invitation.Status().String(),
		invitation.ExpiresAt(),
		invitation.AcceptedAt(),
		invitation.RevokedAt(),
		invitation.UpdatedAt(),
	)
	if err != nil {
		return mapInvitationWriteError(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return employeeout.ErrInvitationNotFound
	}
	return nil
}

func (r *InvitationRepository) UpdateDeliveryStatus(
	ctx context.Context,
	tenantID, invitationID, tokenHash string,
	status employeedomain.InvitationStatus,
	at time.Time,
) error {
	if status != employeedomain.InvitationStatusDelivered &&
		status != employeedomain.InvitationStatusFailed &&
		status != employeedomain.InvitationStatusExpired {
		return customerrors.NewInternalServerError(fmt.Sprintf("employee postgres: invalid invitation delivery status %q", status))
	}
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(ctx, `UPDATE employee_invitations
		SET status = $5, updated_at = $4
		WHERE tenant_id = $1 AND id = $2 AND token_hash = $3
		  AND status IN ('PENDING', 'DELIVERED', 'FAILED')
		  AND (($5 = 'EXPIRED' AND expires_at <= $4)
		    OR ($5 IN ('DELIVERED', 'FAILED') AND expires_at > $4))`,
		tenantID, invitationID, tokenHash, at.UTC(), status.String())
	return mapInvitationWriteError(err)
}

func (r *InvitationRepository) ListByTenantID(
	ctx context.Context,
	tenantID string,
	filter employeeout.InvitationFilter,
	limit, offset int,
) ([]*employeedomain.Invitation, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return nil, err
	}
	where, args := invitationFilterSQL(tenantID, filter)
	args = append(args, limit, offset)
	query := fmt.Sprintf(`SELECT %s FROM employee_invitations WHERE %s
		ORDER BY created_at DESC, id LIMIT $%d OFFSET $%d`,
		invitationColumns, where, len(args)-1, len(args))
	var models []invitationModel
	if err := executor.SelectContext(ctx, &models, query, args...); err != nil {
		return nil, err
	}
	invitations := make([]*employeedomain.Invitation, 0, len(models))
	for _, model := range models {
		invitation, err := model.toDomain()
		if err != nil {
			return nil, err
		}
		invitations = append(invitations, invitation)
	}
	return invitations, nil
}

func (r *InvitationRepository) CountByTenantID(
	ctx context.Context,
	tenantID string,
	filter employeeout.InvitationFilter,
) (int, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return 0, err
	}
	where, args := invitationFilterSQL(tenantID, filter)
	var count int
	if err := executor.GetContext(ctx, &count,
		`SELECT count(*) FROM employee_invitations WHERE `+where, args...); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *InvitationRepository) getInvitation(
	ctx context.Context,
	query string,
	args ...any,
) (*employeedomain.Invitation, error) {
	executor, err := r.repository.Executor(ctx)
	if err != nil {
		return nil, err
	}
	var model invitationModel
	if err := executor.GetContext(ctx, &model, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, employeeout.ErrInvitationNotFound
		}
		return nil, err
	}
	return model.toDomain()
}

type invitationModel struct {
	ID           string     `db:"id"`
	TenantID     string     `db:"tenant_id"`
	MembershipID string     `db:"membership_id"`
	InvitedBy    string     `db:"invited_by"`
	Email        string     `db:"email"`
	TokenHash    string     `db:"token_hash"`
	Status       string     `db:"status"`
	ExpiresAt    time.Time  `db:"expires_at"`
	AcceptedAt   *time.Time `db:"accepted_at"`
	RevokedAt    *time.Time `db:"revoked_at"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
}

func (m invitationModel) toDomain() (*employeedomain.Invitation, error) {
	return employeedomain.ReconstituteInvitation(
		m.ID,
		m.TenantID,
		m.MembershipID,
		m.InvitedBy,
		m.Email,
		m.TokenHash,
		m.Status,
		m.ExpiresAt,
		m.AcceptedAt,
		m.RevokedAt,
		m.CreatedAt,
		m.UpdatedAt,
	)
}

func invitationFilterSQL(tenantID string, filter employeeout.InvitationFilter) (string, []any) {
	where := "tenant_id = $1"
	args := []any{tenantID}
	if filter.Status != "" {
		args = append(args, filter.Status.String())
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	return where, args
}

func mapInvitationWriteError(err error) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		switch pqErr.Constraint {
		case "uq_invitation_email_live":
			return employeedomain.ErrEmployeeEmailAlreadyExists
		case "employee_invitations_token_hash_key":
			return employeedomain.ErrInvalidInvitationTokenHash
		}
	}
	return customerrors.WrapInternalServerError("employee postgres: write invitation", err)
}
