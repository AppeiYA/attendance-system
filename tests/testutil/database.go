package testutil

import (
	"context"
	"fmt"
	"time"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const (
	tenantTestPostgresImage = "postgres:16-alpine"
	tenantTestDBName        = "attendance_integration"
	tenantTestAdminUser     = "postgres"
	tenantTestAdminPassword = "postgres"
	tenantTestAppUser       = "attendance_app"
	tenantTestAppPassword   = "app_password"
)

// TenantTestDatabase holds two connections: the migration role owns the
// schema, the app role is what the code under test uses. The app role has no
// ownership and no BYPASSRLS, so PostgreSQL RLS is actually enforced.
type TenantTestDatabase struct {
	Container *postgres.PostgresContainer
	Admin     *sqlx.DB
	App       *appdb.DB
	AdminDSN  string
}

// SetupTenantTestDatabase starts PostgreSQL, applies the integration fixture
// migrations, and connects the runtime pool as the app role.
func SetupTenantTestDatabase(
	ctx context.Context,
	migrationsPath string,
) (*TenantTestDatabase, error) {
	container, err := postgres.Run(
		ctx,
		tenantTestPostgresImage,
		postgres.WithDatabase(tenantTestDBName),
		postgres.WithUsername(tenantTestAdminUser),
		postgres.WithPassword(tenantTestAdminPassword),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, fmt.Errorf("start postgres container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		_ = terminateContainer(container)
		return nil, fmt.Errorf("container host: %w", err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		_ = terminateContainer(container)
		return nil, fmt.Errorf("container port: %w", err)
	}

	adminDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port.Port(), tenantTestAdminUser, tenantTestAdminPassword, tenantTestDBName,
	)
	admin, err := sqlx.Connect("postgres", adminDSN)
	if err != nil {
		_ = terminateContainer(container)
		return nil, fmt.Errorf("connect as migration role: %w", err)
	}

	// golang-migrate needs a URL-form DSN; sqlx uses the key/value form above.
	migrationURL, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = admin.Close()
		_ = terminateContainer(container)
		return nil, fmt.Errorf("container connection string: %w", err)
	}
	if err := RunMigrations(migrationURL, migrationsPath); err != nil {
		_ = admin.Close()
		_ = terminateContainer(container)
		return nil, fmt.Errorf("apply integration migrations: %w", err)
	}

	// Build the app-role config directly: integration tests should not depend
	// on process-wide environment variables. MaxOpenConns=1 forces connection
	// reuse, which is what makes the RLS-setting leak test meaningful.
	appConfig := config.AppDBConfig{
		DBConfig: config.DBConfig{
			Host:               host,
			Port:               port.Port(),
			User:               tenantTestAppUser,
			Password:           tenantTestAppPassword,
			Name:               tenantTestDBName,
			SSLMode:            "disable",
			MaxOpenConnections: 1,
			MaxIdleConnections: 1,
			MaxLifetimeMinutes: 30,
		},
	}
	app, err := appdb.Connect(appConfig)
	if err != nil {
		_ = admin.Close()
		_ = terminateContainer(container)
		return nil, fmt.Errorf("connect as app role: %w", err)
	}

	return &TenantTestDatabase{
		Container: container,
		Admin:     admin,
		App:       app,
		AdminDSN:  adminDSN,
	}, nil
}

func (db *TenantTestDatabase) Close() error {
	if db == nil {
		return nil
	}
	if db.App != nil {
		_ = db.App.Close()
	}
	if db.Admin != nil {
		_ = db.Admin.Close()
	}
	return terminateContainer(db.Container)
}

func terminateContainer(container *postgres.PostgresContainer) error {
	if container == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := container.Terminate(ctx); err != nil {
		return fmt.Errorf("terminate postgres container: %w", err)
	}
	return nil
}
