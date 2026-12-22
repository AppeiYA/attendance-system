package employeepostgres

import (
	"context"
	"errors"
	"regexp"
	"testing"

	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func TestFindByTokenHashUsesAmbientTransaction(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer sqlDB.Close()

	sqlxDB := sqlx.NewDb(sqlDB, "postgres")
	database := appdb.New(sqlxDB)
	repository := NewInvitationRepository(
		appdb.NewRepository(database),
		appdb.NewGlobalRepository(database),
	)

	mock.ExpectBegin()
	tx, err := sqlxDB.BeginTxx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin ambient transaction: %v", err)
	}
	ctx := appdb.WithExecutor(context.Background(), tx)

	const tokenHash = "token-hash"
	execExpectation := mock.ExpectExec(regexp.QuoteMeta("SELECT set_config('app.invitation_token_hash', $1, true)"))
	execExpectation.WithArgs(tokenHash).WillReturnResult(sqlmock.NewResult(0, 1))
	queryExpectation := mock.ExpectQuery(`(?s)SELECT .* FROM employee_invitations WHERE token_hash = \$1`)
	queryExpectation.WithArgs(tokenHash).WillReturnRows(sqlmock.NewRows([]string{"id"}))

	if _, err := repository.FindByTokenHash(ctx, tokenHash); !errors.Is(err, employeeout.ErrInvitationNotFound) {
		t.Fatalf("FindByTokenHash error = %v, want %v", err, employeeout.ErrInvitationNotFound)
	}

	mock.ExpectRollback()
	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback ambient transaction: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
