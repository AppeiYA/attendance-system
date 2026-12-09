//go:build integration

package integration_test

import (
	"context"
	"errors"
	"testing"

	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/tests/testutil"
	"github.com/google/uuid"
)

type tenantFixture struct {
	suite   *testutil.TenantTestDatabase
	tenantA uuid.UUID
	tenantB uuid.UUID
	noteBID uuid.UUID
}

func newTenantFixture(t *testing.T) *tenantFixture {
	t.Helper()

	suite, err := testutil.SetupTenantTestDatabase(
		context.Background(),
		"tests/integrations/migrations",
	)
	if err != nil {
		t.Fatalf("setup tenant test database: %v", err)
	}
	t.Cleanup(func() {
		if err := suite.Close(); err != nil {
			t.Errorf("close tenant test database: %v", err)
		}
	})

	fixture := &tenantFixture{
		suite:   suite,
		tenantA: uuid.New(),
		tenantB: uuid.New(),
		noteBID: uuid.New(),
	}

	// The migration role is a superuser, so it can seed rows for both tenants
	// despite FORCE ROW LEVEL SECURITY.
	if _, err := suite.Admin.Exec(
		`INSERT INTO tenant_notes (id, tenant_id, title) VALUES ($1, $2, $3), ($4, $5, $6)`,
		uuid.New(), fixture.tenantA, "a-note",
		fixture.noteBID, fixture.tenantB, "b-note",
	); err != nil {
		t.Fatalf("seed tenant notes: %v", err)
	}

	return fixture
}

func TestIntegration_TenantACannotReadTenantBRows(t *testing.T) {
	fixture := newTenantFixture(t)
	tm := appdb.NewTransactionManager(fixture.suite.App)
	ctx := appdb.WithTenant(context.Background(), fixture.tenantA)

	err := tm.WithinTransaction(ctx, func(ctx context.Context) error {
		exec, err := appdb.NewRepository(fixture.suite.App).Executor(ctx)
		if err != nil {
			return err
		}

		var titles []string
		if err := exec.SelectContext(ctx, &titles, `SELECT title FROM tenant_notes`); err != nil {
			return err
		}
		if len(titles) != 1 || titles[0] != "a-note" {
			t.Errorf("tenant A saw %v, want only [a-note]", titles)
		}

		var leaked int
		if err := exec.GetContext(
			ctx, &leaked, `SELECT count(*) FROM tenant_notes WHERE id = $1`, fixture.noteBID,
		); err != nil {
			return err
		}
		if leaked != 0 {
			t.Errorf("tenant A could see tenant B's row: count=%d", leaked)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("tenant A transaction: %v", err)
	}
}

func TestIntegration_InsertWithoutTenantFails(t *testing.T) {
	fixture := newTenantFixture(t)
	tm := appdb.NewTransactionManager(fixture.suite.App)

	called := false
	err := tm.WithinTransaction(context.Background(), func(context.Context) error {
		called = true
		return nil
	})
	if !errors.Is(err, appdb.ErrNoTenantContext) {
		t.Fatalf("expected ErrNoTenantContext, got %v", err)
	}
	if called {
		t.Fatal("fn must not run without a tenant")
	}

	// The only route to the pool is the explicitly named global repository.
	// Without an RLS setting, WITH CHECK rejects the insert.
	global := appdb.NewGlobalRepository(fixture.suite.App)
	_, err = global.Executor().ExecContext(
		context.Background(),
		`INSERT INTO tenant_notes (id, tenant_id, title) VALUES ($1, $2, $3)`,
		uuid.New(), fixture.tenantA, "no-tenant-insert",
	)
	if err == nil {
		t.Fatal("expected RLS to reject an insert without a tenant setting")
	}

	var count int
	if err := fixture.suite.Admin.Get(
		&count, `SELECT count(*) FROM tenant_notes WHERE title = $1`, "no-tenant-insert",
	); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("unexpected row inserted without tenant: count=%d", count)
	}
}

func TestIntegration_TenantSettingDoesNotLeakAfterCommit(t *testing.T) {
	fixture := newTenantFixture(t)
	tm := appdb.NewTransactionManager(fixture.suite.App)
	ctx := appdb.WithTenant(context.Background(), fixture.tenantA)

	if err := tm.WithinTransaction(ctx, func(ctx context.Context) error {
		exec, err := appdb.NewRepository(fixture.suite.App).Executor(ctx)
		if err != nil {
			return err
		}
		var count int
		return exec.GetContext(ctx, &count, `SELECT count(*) FROM tenant_notes`)
	}); err != nil {
		t.Fatalf("tenant transaction: %v", err)
	}

	// MaxOpenConns=1 forces this query onto the same physical connection the
	// transaction just returned to the pool.
	global := appdb.NewGlobalRepository(fixture.suite.App)
	var setting *string
	if err := global.Executor().QueryRowxContext(
		context.Background(),
		`SELECT current_setting('app.current_tenant', true)`,
	).Scan(&setting); err != nil {
		t.Fatalf("read app.current_tenant: %v", err)
	}
	if setting != nil && *setting != "" {
		t.Fatalf("tenant setting leaked into pooled connection: %q", *setting)
	}
}
