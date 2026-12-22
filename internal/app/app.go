// Package app wires the adapters and use cases into a runnable HTTP API.
//
// Construction is explicit: this package is the composition root, so it is
// the only place that knows about both the inbound HTTP adapters and the
// outbound Postgres, Redis and JWT adapters.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"

	"github.com/AppeiYA/attendance-system/docs"
	employeemodule "github.com/AppeiYA/attendance-system/internal/employee"
	identitymodule "github.com/AppeiYA/attendance-system/internal/identity"
	identityhttp "github.com/AppeiYA/attendance-system/internal/identity/adapters/in/http"
	jwtadapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/jwt"
	organizationmodule "github.com/AppeiYA/attendance-system/internal/organization"
	platformmodule "github.com/AppeiYA/attendance-system/internal/platform"
	platformhttp "github.com/AppeiYA/attendance-system/internal/platform/adapters/in/http"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/apidocs"
	sharedasynq "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/generator"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/hasher"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/logger"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
)

// App wraps the HTTP API and its dependencies.
type App struct {
	logger   *slog.Logger
	config   *config.Config
	database *appdb.DB
	redis    *sharedredis.Redis
	router   *gin.Engine

	identityModule *identitymodule.Module
	identityAuth   *identityhttp.AuthMiddleware

	employeeModule *employeemodule.Module

	organizationModule *organizationmodule.Module

	platformModule *platformmodule.Module
	platformAuth   *platformhttp.AuthMiddleware
}

// New builds the application. It connects PostgreSQL and Redis and constructs
// the domain modules and their adapters; it does not start listening.
func New(
	ctx context.Context,
	cfg *config.Config,
	log *slog.Logger,
) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("app: config is required")
	}
	if log == nil {
		log = logger.New(logger.Options{Level: cfg.Log.Level, Format: cfg.Log.Format})
	}

	if cfg.App.Env == config.ProdEnv {
		gin.SetMode(gin.ReleaseMode)
	}

	database, err := appdb.Connect(cfg.AppDB)
	if err != nil {
		return nil, fmt.Errorf("connect application database: %w", err)
	}

	redisClient, err := sharedredis.Connect(cfg.Redis)
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("connect redis: %w", err)
	}

	ids := &generator.IDGenerator{}
	opaqueTokens := &generator.TokenGenerator{}

	passwordHasher := hasher.NewPasswordHasher()
	if cfg.Identity.BcryptCost > 0 {
		passwordHasher = hasher.NewPasswordHasherWithCost(cfg.Identity.BcryptCost)
	}

	accessTokens, err := jwtadapter.NewService(cfg.Identity)
	if err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("build jwt service: %w", err)
	}

	infraRedis := redisClient.Infra()
	repository := appdb.NewRepository(database)
	globalRepository := appdb.NewGlobalRepository(database)
	transactions := appdb.NewTransactionManager(database)
	globalTransactions := appdb.NewGlobalTransactionManager(database)

	asynqQueue := sharedasynq.NewAsynqQueue(
		asynq.NewClientFromRedisClient(redisClient.Client()),
		cfg.Worker,
	)
	ipLimiter := ratelimit.New(infraRedis, cfg.Redis.KeyPrefix, ratelimit.WithFailOpen())

	app := &App{
		logger:   log,
		config:   cfg,
		database: database,
		redis:    redisClient,
	}
	api, err := app.InitializeRouter()
	if err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("initialize router: %w", err)
	}

	if err := app.InitializeIdentity(cfg, globalRepository, infraRedis, globalTransactions, passwordHasher, accessTokens, asynqQueue, ids, opaqueTokens, ipLimiter, api); err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("build identity module: %w", err)
	}
	if err := app.InitializeEmployee(
		repository,
		globalRepository,
		transactions,
		ids,
		opaqueTokens,
		asynqQueue,
		api,
		app.identityAuth.RequireUser(),
	); err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("build employee module: %w", err)
	}
	if err := app.InitializeOrganization(repository, transactions, ids, api, app.identityAuth.RequireUser()); err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("build organization module: %w", err)
	}
	if err := app.InitiailizePlatform(cfg, globalRepository, infraRedis, accessTokens, passwordHasher, ids, opaqueTokens, ipLimiter, api); err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("build platform module: %w", err)
	}

	if err := apidocs.Register(app.router, docs.OpenAPISpec); err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("register api docs: %w", err)
	}

	_ = ctx

	return app, nil
}

// Router exposes the configured Gin engine, primarily for tests.
func (a *App) Router() *gin.Engine {
	return a.router
}

// Run serves HTTP until ctx is cancelled or the server fails.
func (a *App) Run(ctx context.Context) error {
	server := &http.Server{
		Addr:         a.config.Server.Address,
		Handler:      a.router,
		ReadTimeout:  a.config.Server.ReadTimeout,
		WriteTimeout: a.config.Server.WriteTimeout,
		IdleTimeout:  a.config.Server.IdleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		a.logger.Info("http server listening", slog.String("address", server.Addr))
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.config.Server.WriteTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown http server: %w", err)
		}
		return nil
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// Close releases the infrastructure connections. It is safe to call after Run
// returns.
func (a *App) Close() error {
	var joined error
	if a.redis != nil {
		joined = errors.Join(joined, a.redis.Close())
	}
	if a.database != nil {
		joined = errors.Join(joined, a.database.Close())
	}
	return joined
}
