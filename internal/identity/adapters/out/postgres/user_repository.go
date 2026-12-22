package identitypostgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/AppeiYA/attendance-system/internal/identity/adapters/out/postgres/models"
	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
)

const userColumns = `id, email, first_name, last_name, phone_number, password_hash,
	is_email_verified, is_active, auth_version, created_at, updated_at`

type UserRepository struct {
	repository appdb.GlobalRepository
}

var _ identityout.UsersRepository = (*UserRepository)(nil)

func NewUserRepository(repository appdb.GlobalRepository) *UserRepository {
	return &UserRepository{repository: repository}
}

func (r *UserRepository) SaveUser(ctx context.Context, user *identitydomain.User) error {
	_, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		`INSERT INTO users (`+userColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		user.ID(),
		user.Email().Value(),
		user.FirstName().Value(),
		user.LastName().Value(),
		nullableString(phoneValue(user)),
		user.PasswordHash().Value(),
		user.IsEmailVerified(),
		user.IsActive(),
		user.AuthVersion(),
		user.CreatedAt(),
		user.UpdatedAt(),
	)
	return mapUserWriteError(err)
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*identitydomain.User, error) {
	return r.getUser(
		ctx,
		`SELECT `+userColumns+` FROM users WHERE lower(email) = lower($1)`,
		email,
	)
}

func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*identitydomain.User, error) {
	return r.getUser(
		ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`,
		id,
	)
}

func (r *UserRepository) FindUserByID(ctx context.Context, id string) (*identitydomain.User, error) {
	return r.GetUserByID(ctx, id)
}

func (r *UserRepository) getUser(ctx context.Context, query string, arg any) (*identitydomain.User, error) {
	var model models.UserModel
	if err := r.repository.Executor(ctx).GetContext(ctx, &model, query, arg); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, identityout.ErrUserNotFound
		}
		return nil, err
	}
	return model.ToDomain()
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *identitydomain.User) error {
	result, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		`UPDATE users
		 SET first_name = $2, last_name = $3, phone_number = $4,
		     is_email_verified = $5, is_active = $6, updated_at = $7
		 WHERE id = $1`,
		user.ID(),
		user.FirstName().Value(),
		user.LastName().Value(),
		nullableString(phoneValue(user)),
		user.IsEmailVerified(),
		user.IsActive(),
		user.UpdatedAt(),
	)
	if err != nil {
		return mapUserWriteError(err)
	}
	return ensureRowAffected(result)
}

func (r *UserRepository) UpdateUserPassword(ctx context.Context, user *identitydomain.User) error {
	result, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		`UPDATE users SET password_hash = $2,
			auth_version = auth_version + 1, updated_at = $3 WHERE id = $1`,
		user.ID(),
		user.PasswordHash().Value(),
		user.UpdatedAt(),
	)
	if err != nil {
		return err
	}
	return ensureRowAffected(result)
}

func (r *UserRepository) SetEmailVerified(ctx context.Context, userID string) error {
	result, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		`UPDATE users SET is_email_verified = TRUE, updated_at = $2 WHERE id = $1`,
		userID,
		time.Now().UTC(),
	)
	if err != nil {
		return err
	}
	return ensureRowAffected(result)
}

func phoneValue(user *identitydomain.User) string {
	if user.PhoneNumber() == nil {
		return ""
	}
	return user.PhoneNumber().Value()
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func ensureRowAffected(result sql.Result) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return identityout.ErrUserNotFound
	}
	return nil
}
