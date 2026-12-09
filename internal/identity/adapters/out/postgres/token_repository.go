package identitypostgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/AppeiYA/attendance-system/internal/identity/adapters/out/postgres/models"
	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
)

const tokenColumns = `id, user_id, token_hash, expires_at, used_at, created_at`

const (
	verificationTokenTable  = "email_verification_tokens"
	passwordResetTokenTable = "password_reset_tokens"
)

// TokenRepository is shared by email-verification and password-reset tokens.
// The table name is fixed by the constructors below and never comes from a
// caller, so it is safe to interpolate into the statements.
type TokenRepository struct {
	repository appdb.GlobalRepository
	table      string
}

var _ identityout.TokenRepository = (*TokenRepository)(nil)

func NewVerificationTokenRepository(repository appdb.GlobalRepository) *TokenRepository {
	return &TokenRepository{repository: repository, table: verificationTokenTable}
}

func NewPasswordResetTokenRepository(repository appdb.GlobalRepository) *TokenRepository {
	return &TokenRepository{repository: repository, table: passwordResetTokenTable}
}

func (r *TokenRepository) Create(ctx context.Context, token *identitydomain.OneTimeToken) error {
	_, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		fmt.Sprintf(`INSERT INTO %s (%s) VALUES ($1,$2,$3,$4,$5,$6)`, r.table, tokenColumns),
		token.ID(),
		token.UserID(),
		token.TokenHash(),
		token.ExpiresAt(),
		token.UsedAt(),
		token.CreatedAt(),
	)
	if isUniqueViolation(err) {
		return identityout.ErrTokenNotFound
	}
	return err
}

func (r *TokenRepository) GetByTokenHash(
	ctx context.Context,
	tokenHash string,
) (*identitydomain.OneTimeToken, error) {
	var model models.TokenModel
	err := r.repository.Executor(ctx).GetContext(
		ctx,
		&model,
		fmt.Sprintf(`SELECT %s FROM %s WHERE token_hash = $1`, tokenColumns, r.table),
		tokenHash,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, identityout.ErrTokenNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *TokenRepository) GetLatestActiveForUser(
	ctx context.Context,
	userID string,
	now time.Time,
) (*identitydomain.OneTimeToken, error) {
	var model models.TokenModel
	err := r.repository.Executor(ctx).GetContext(
		ctx,
		&model,
		fmt.Sprintf(
			`SELECT %s FROM %s
			 WHERE user_id = $1 AND used_at IS NULL AND expires_at > $2
			 ORDER BY created_at DESC LIMIT 1`,
			tokenColumns, r.table,
		),
		userID,
		now,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, identityout.ErrTokenNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *TokenRepository) CountCreatedSince(
	ctx context.Context,
	userID string,
	since time.Time,
) (int, error) {
	var count int
	err := r.repository.Executor(ctx).GetContext(
		ctx,
		&count,
		fmt.Sprintf(`SELECT count(*) FROM %s WHERE user_id = $1 AND created_at >= $2`, r.table),
		userID,
		since,
	)
	return count, err
}

func (r *TokenRepository) InvalidateActiveForUser(
	ctx context.Context,
	userID string,
	at time.Time,
) error {
	_, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		fmt.Sprintf(`UPDATE %s SET used_at = $2 WHERE user_id = $1 AND used_at IS NULL`, r.table),
		userID,
		at,
	)
	return err
}

func (r *TokenRepository) InvalidateActiveForUserExcept(
	ctx context.Context,
	userID, exceptHash string,
	at time.Time,
) error {
	_, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		fmt.Sprintf(`UPDATE %s SET used_at = $3
			WHERE user_id = $1 AND token_hash <> $2 AND used_at IS NULL`, r.table),
		userID,
		exceptHash,
		at,
	)
	return err
}

func (r *TokenRepository) DeleteByTokenHash(ctx context.Context, tokenHash string) error {
	_, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE token_hash = $1`, r.table),
		tokenHash,
	)
	return err
}

func (r *TokenRepository) Consume(
	ctx context.Context,
	tokenHash, userID string,
	now time.Time,
) (*identitydomain.OneTimeToken, error) {
	var model models.TokenModel
	err := r.repository.Executor(ctx).QueryRowxContext(
		ctx,
		fmt.Sprintf(
			`UPDATE %s SET used_at = $3
			 WHERE token_hash = $1 AND user_id = $2 AND used_at IS NULL AND expires_at > $3
			 RETURNING %s`,
			r.table, tokenColumns,
		),
		tokenHash,
		userID,
		now,
	).StructScan(&model)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, identityout.ErrTokenNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *TokenRepository) DeleteOlderThan(ctx context.Context, before time.Time) (int64, error) {
	result, err := r.repository.Executor(ctx).ExecContext(
		ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE created_at < $1`, r.table),
		before,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
