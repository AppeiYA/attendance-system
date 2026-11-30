package db

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

func newMockDB(t *testing.T) (*DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	return New(sqlx.NewDb(sqlDB, "postgres")), mock
}

func tenantContext(t *testing.T) (context.Context, uuid.UUID) {
	t.Helper()
	tenantID := uuid.New()
	return WithTenant(context.Background(), tenantID), tenantID
}

func expectSetTenant(mock sqlmock.Sqlmock, tenantID uuid.UUID) {
	mock.ExpectExec(regexp.QuoteMeta(setTenantSQL)).
		WithArgs(tenantID.String()).
		WillReturnResult(sqlmock.NewResult(0, 0))
}

func TestTransactionManager_WithinTransaction_Commit(t *testing.T) {
	db, mock := newMockDB(t)
	ctx, tenantID := tenantContext(t)

	mock.ExpectBegin()
	expectSetTenant(mock, tenantID)
	mock.ExpectCommit()

	m := NewTransactionManager(db)

	var gotExec Executor
	committed := false
	err := m.WithinTransaction(ctx, func(ctx context.Context) error {
		committed = true
		exec, err := db.Executor(ctx)
		if err != nil {
			return err
		}
		gotExec = exec
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !committed {
		t.Fatal("expected fn to be called")
	}
	if _, ok := gotExec.(*sqlx.Tx); !ok {
		t.Errorf("expected transaction executor in context, got %T", gotExec)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestTransactionManager_WithinTransaction_RollsBackOnError(t *testing.T) {
	db, mock := newMockDB(t)
	ctx, tenantID := tenantContext(t)
	fnErr := errors.New("fn failed")

	mock.ExpectBegin()
	expectSetTenant(mock, tenantID)
	mock.ExpectRollback()

	m := NewTransactionManager(db)

	err := m.WithinTransaction(ctx, func(context.Context) error {
		return fnErr
	})
	if !errors.Is(err, fnErr) {
		t.Fatalf("expected fnErr, got: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestTransactionManager_WithinTransaction_CommitError(t *testing.T) {
	db, mock := newMockDB(t)
	ctx, tenantID := tenantContext(t)
	commitErr := errors.New("commit failed")

	mock.ExpectBegin()
	expectSetTenant(mock, tenantID)
	mock.ExpectCommit().WillReturnError(commitErr)
	// The deferred rollback short-circuits with sql.ErrTxDone after a failed
	// commit, so no driver-level rollback is expected.

	m := NewTransactionManager(db)

	err := m.WithinTransaction(ctx, func(context.Context) error {
		return nil
	})
	if !errors.Is(err, commitErr) {
		t.Fatalf("expected commitErr, got: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestTransactionManager_WithinTransaction_NoTenant(t *testing.T) {
	db, mock := newMockDB(t)
	m := NewTransactionManager(db)

	called := false
	err := m.WithinTransaction(context.Background(), func(context.Context) error {
		called = true
		return nil
	})
	if !errors.Is(err, ErrNoTenantContext) {
		t.Fatalf("expected ErrNoTenantContext, got: %v", err)
	}
	if called {
		t.Fatal("fn must not run without a tenant")
	}
	// No BeginTxx was expected, which also asserts no transaction was opened.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestTransactionManager_WithinTransaction_NestedReusesTx(t *testing.T) {
	db, mock := newMockDB(t)
	ctx, tenantID := tenantContext(t)

	// Only one BeginTxx and one set_config are expected, even though
	// WithinTransaction is called twice.
	mock.ExpectBegin()
	expectSetTenant(mock, tenantID)
	mock.ExpectCommit()

	m := NewTransactionManager(db)

	err := m.WithinTransaction(ctx, func(ctx context.Context) error {
		return m.WithinTransaction(ctx, func(inner context.Context) error {
			exec, err := db.Executor(inner)
			if err != nil {
				return err
			}
			if _, ok := exec.(*sqlx.Tx); !ok {
				t.Errorf("expected nested call to reuse the tx, got %T", exec)
			}
			return nil
		})
	})
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestTransactionManager_WithinTransaction_PanicRollsBackAndRepanics(t *testing.T) {
	db, mock := newMockDB(t)
	ctx, tenantID := tenantContext(t)

	mock.ExpectBegin()
	expectSetTenant(mock, tenantID)
	mock.ExpectRollback()

	m := NewTransactionManager(db)

	func() {
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected the panic to be re-raised")
			}
			if r != "boom" {
				t.Fatalf("unexpected panic value: %v", r)
			}
		}()
		_ = m.WithinTransaction(ctx, func(context.Context) error {
			panic("boom")
		})
	}()

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDB_Ping(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectPing()

	if err := db.Ping(context.Background()); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRepository_Executor_RequiresTransaction(t *testing.T) {
	db, _ := newMockDB(t)

	repo := NewRepository(db)
	if _, err := repo.Executor(context.Background()); !errors.Is(err, ErrNoTransaction) {
		t.Fatalf("expected ErrNoTransaction, got: %v", err)
	}
	if _, err := db.Executor(context.Background()); !errors.Is(err, ErrNoTransaction) {
		t.Fatalf("expected ErrNoTransaction from DB, got: %v", err)
	}
}

func TestRepository_Executor_UsesContextTx(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectBegin()

	tx, err := db.pool().BeginTxx(context.Background(), nil)
	if err != nil {
		t.Fatalf("failed to begin tx: %v", err)
	}

	ctx := WithExecutor(context.Background(), tx)
	exec, err := NewRepository(db).Executor(ctx)
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if got, ok := exec.(*sqlx.Tx); !ok || got != tx {
		t.Errorf("expected transaction executor from context, got %T", exec)
	}

	mock.ExpectRollback()
	if err := tx.Rollback(); err != nil {
		t.Fatalf("failed to roll back tx: %v", err)
	}
}

func TestGlobalRepository_Executor_UsesPool(t *testing.T) {
	db, _ := newMockDB(t)

	repo := NewGlobalRepository(db)
	if got := repo.Executor(); got != db.pool() {
		t.Errorf("expected global repository to use the pool, got %T", got)
	}
	if got := repo.Pool(); got != db.pool() {
		t.Errorf("expected global repository to expose the pool, got %T", got)
	}
}
