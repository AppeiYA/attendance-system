package platformpostgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
)

const userColumns = `id, email, name, password_hash, is_active, created_at, updated_at`

type userModel struct {
	ID           string    `db:"id"`
	Email        string    `db:"email"`
	Name         string    `db:"name"`
	PasswordHash string    `db:"password_hash"`
	IsActive     bool      `db:"is_active"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

func (m userModel) toDomain() (*platformdomain.PlatformUser, error) {
	return platformdomain.ReconstitutePlatformUser(
		m.ID,
		m.Email,
		m.Name,
		m.PasswordHash,
		m.IsActive,
		m.CreatedAt,
		m.UpdatedAt,
	)
}

// PlatformUserRepository stores platform operators. Like the tenant user
// repository it is a global table: it has no tenant column and no RLS policy.
type PlatformUserRepository struct {
	repository appdb.GlobalRepository
}

var _ platformout.PlatformUsersRepository = (*PlatformUserRepository)(nil)

func NewPlatformUserRepository(repository appdb.GlobalRepository) *PlatformUserRepository {
	return &PlatformUserRepository{repository: repository}
}

func (r *PlatformUserRepository) Save(
	ctx context.Context,
	user *platformdomain.PlatformUser,
) error {
	_, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		`INSERT INTO platform_users (`+userColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		user.ID(),
		user.Email().Value(),
		user.Name(),
		user.PasswordHash(),
		user.IsActive(),
		user.CreatedAt(),
		user.UpdatedAt(),
	)
	return mapUserWriteError(err)
}

func (r *PlatformUserRepository) Update(
	ctx context.Context,
	user *platformdomain.PlatformUser,
) error {
	result, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		`UPDATE platform_users
		 SET email = $2, name = $3, password_hash = $4, is_active = $5, updated_at = $6
		 WHERE id = $1`,
		user.ID(),
		user.Email().Value(),
		user.Name(),
		user.PasswordHash(),
		user.IsActive(),
		user.UpdatedAt(),
	)
	if err != nil {
		return mapUserWriteError(err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return platformout.ErrPlatformUserNotFound
	}
	return nil
}

func (r *PlatformUserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*platformdomain.PlatformUser, error) {
	var model userModel
	err := r.repository.Executor(ctx).GetContext(
		ctx,
		&model,
		`SELECT `+userColumns+` FROM platform_users WHERE lower(email) = lower($1)`,
		email,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, platformout.ErrPlatformUserNotFound
		}
		return nil, err
	}
	return model.toDomain()
}

func (r *PlatformUserRepository) GetByID(
	ctx context.Context,
	id string,
) (*platformdomain.PlatformUser, error) {
	var model userModel
	err := r.repository.Executor(ctx).GetContext(
		ctx,
		&model,
		`SELECT `+userColumns+` FROM platform_users WHERE id = $1`,
		id,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, platformout.ErrPlatformUserNotFound
		}
		return nil, err
	}
	return model.toDomain()
}
