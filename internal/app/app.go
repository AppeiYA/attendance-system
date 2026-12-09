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
	identityhttp "github.com/AppeiYA/attendance-system/internal/identity/adapters/in/http"
	jwtadapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/jwt"
	identitypostgres "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/postgres"
	identityredis "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/redis"
	identityworkeradapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/worker"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	identityusecase "github.com/AppeiYA/attendance-system/internal/identity/usecase"
	platformhttp "github.com/AppeiYA/attendance-system/internal/platform/adapters/in/http"
	platformpostgres "github.com/AppeiYA/attendance-system/internal/platform/adapters/out/postgres"
	platformusecase "github.com/AppeiYA/attendance-system/internal/platform/usecase"
	sharedasynq "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/apidocs"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/generator"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/hasher"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/logger"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
	"github.com/AppeiYA/attendance-system/internal/worker"
)

// App wraps the HTTP API and its dependencies.
type App struct {
	logger   *slog.Logger
	config   *config.Config
	database *appdb.DB
	redis    *sharedredis.Redis
	router   *gin.Engine
	worker   *worker.Worker
}

// Options allows tests to replace adapters that have external side effects.
// Production callers pass nothing and get the real defaults.
type Options struct {
	// EmailSender replaces the no-op sender. Integration tests use it to
	// capture the one-time tokens that the API never returns to the caller.
	EmailSender identityout.EmailSender
	// StartEmailWorker starts the shared task consumer in-process. Production
	// runs the consumer separately with cmd/worker.
	StartEmailWorker bool
}

// New builds the application. It connects PostgreSQL and Redis and constructs
// both the user and platform surfaces; it does not start listening.
func New(
	ctx context.Context,
	cfg *config.Config,
	log *slog.Logger,
	options ...Options,
) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("app: config is required")
	}
	if log == nil {
		log = logger.New(logger.Options{Level: cfg.Log.Level, Format: cfg.Log.Format})
	}

	var opts Options
	if len(options) > 0 {
		opts = options[0]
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

	globalRepository := appdb.NewGlobalRepository(database)

	userRepository := identitypostgres.NewUserRepository(globalRepository)
	tenantRepository := identitypostgres.NewTenantRepository(globalRepository)
	verificationTokens := identitypostgres.NewVerificationTokenRepository(globalRepository)
	passwordResetTokens := identitypostgres.NewPasswordResetTokenRepository(globalRepository)
	transactions := appdb.NewGlobalTransactionManager(database)

	userSessions := identityredis.NewRefreshSessionRepository(
		infraRedis, cfg.Redis.KeyPrefix, cfg.Identity.UserRefreshTTL,
	)

	asynqQueue := sharedasynq.NewAsynqQueue(
		asynq.NewClientFromRedisClient(redisClient.Client()),
		cfg.Worker,
	)
	emailEnqueuer := identityworkeradapter.NewEmailEnqueuer(asynqQueue, cfg.Frontend)

	identityUseCases, err := identityusecase.New(
		identityusecase.Config{
			VerificationTokenTTL:         cfg.Identity.VerificationTokenTTL,
			VerificationResendCooldown:   cfg.Identity.VerificationResendCooldown,
			PasswordResetTokenTTL:        cfg.Identity.PasswordResetTokenTTL,
			PasswordResetRequestCooldown: cfg.Identity.PasswordResetRequestCooldown,
			PasswordResetMaxPerHour:      cfg.Identity.PasswordResetMaxPerHour,
			CleanupRetention:             cfg.Identity.CleanupRetention,
		},
		identityusecase.Dependencies{
			Users:               userRepository,
			Tenants:             tenantRepository,
			VerificationTokens:  verificationTokens,
			PasswordResetTokens: passwordResetTokens,
			Sessions:            userSessions,
			Tokens:              accessTokens,
			Hasher:              passwordHasher,
			OpaqueTokens:        opaqueTokens,
			IDs:                 ids,
			EmailEnqueuer:       emailEnqueuer,
			Transactions:        transactions,
			Logger:              log,
		},
	)
	if err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("build identity use cases: %w", err)
	}

	identityAuth := identityhttp.NewAuthMiddleware(accessTokens, userRepository, userSessions)

	ipLimiter := ratelimit.New(infraRedis, cfg.Redis.KeyPrefix, ratelimit.WithFailOpen())
	loginAttemptLimiter := ratelimit.New(
		infraRedis, cfg.Redis.KeyPrefix, ratelimit.WithFailClosed(),
	)

	identityHandler := identityhttp.NewHandler(
		identityUseCases,
		identityAuth,
		ipLimiter,
		loginAttemptLimiter,
		&cfg.RateLimit,
	)

	platformUserRepository := platformpostgres.NewPlatformUserRepository(globalRepository)
	platformAuditRepository := platformpostgres.NewPlatformAuditRepository(globalRepository)
	platformSessions := identityredis.NewPlatformRefreshSessionRepository(
		infraRedis, cfg.Redis.KeyPrefix, cfg.Identity.PlatformRefreshTTL,
	)

	platformUseCases, err := platformusecase.New(platformusecase.Dependencies{
		Users:        platformUserRepository,
		Sessions:     platformSessions,
		Tokens:       accessTokens,
		Hasher:       passwordHasher,
		OpaqueTokens: opaqueTokens,
		IDs:          ids,
		Audit:        platformAuditRepository,
		Logger:       log,
	})
	if err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("build platform use cases: %w", err)
	}

	platformAllowlist, err := platformhttp.NewIPAllowlist(cfg.Platform.IPAllowlist)
	if err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("build platform ip allowlist: %w", err)
	}

	platformAuth := platformhttp.NewAuthMiddleware(accessTokens, platformUserRepository, platformSessions)
	platformLoginLimiter := ratelimit.New(
		infraRedis, cfg.Redis.KeyPrefix, ratelimit.WithFailClosed(),
	)
	platformHandler := platformhttp.NewHandler(
		platformUseCases,
		platformAuth,
		platformAllowlist,
		ipLimiter,
		platformLoginLimiter,
		&cfg.RateLimit,
	)

	router := gin.New()
	// Gin trusts every proxy by default. Applying the configured trust list
	// explicitly keeps X-Forwarded-For from spoofing the client IP used by
	// the rate limiters and the platform allowlist.
	if err := ratelimit.ConfigureTrustedProxiesFromConfig(router, cfg.RateLimit); err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("configure trusted proxies: %w", err)
	}
	router.Use(logger.GinLogger(log), logger.GinRecovery(log))

	api := router.Group(cfg.API.BaseURL)
	api.GET("/healthz", func(c *gin.Context) {
		if err := database.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "database": "down"})
			return
		}
		if err := redisClient.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "redis": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	identityHandler.RegisterRoutes(api)
	platformHandler.RegisterRoutes(api)

	if err := apidocs.Register(router, docs.OpenAPISpec); err != nil {
		_ = redisClient.Close()
		_ = database.Close()
		return nil, fmt.Errorf("register api docs: %w", err)
	}

	var backgroundWorker *worker.Worker
	if opts.StartEmailWorker {
		var registrars []worker.Registrar
		if opts.EmailSender != nil {
			emailHandler, err := identityworkeradapter.NewEmailHandler(opts.EmailSender, log)
			if err != nil {
				_ = redisClient.Close()
				_ = database.Close()
				return nil, fmt.Errorf("build email handler: %w", err)
			}
			registrars = []worker.Registrar{emailHandler}
		} else {
			registrars, err = worker.DefaultRegistrars(cfg, log)
			if err != nil {
				_ = redisClient.Close()
				_ = database.Close()
				return nil, fmt.Errorf("build worker handlers: %w", err)
			}
		}
		backgroundWorker, err = worker.New(cfg, log, worker.Options{Registrars: registrars})
		if err != nil {
			_ = redisClient.Close()
			_ = database.Close()
			return nil, fmt.Errorf("build worker: %w", err)
		}
		if err := backgroundWorker.Start(); err != nil {
			closeErr := backgroundWorker.Close()
			_ = redisClient.Close()
			_ = database.Close()
			return nil, errors.Join(fmt.Errorf("start worker: %w", err), closeErr)
		}
	}

	_ = ctx

	return &App{
		logger:   log,
		config:   cfg,
		database: database,
		redis:    redisClient,
		router:   router,
		worker:   backgroundWorker,
	}, nil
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
	if a.worker != nil {
		joined = errors.Join(joined, a.worker.Close())
	}
	if a.redis != nil {
		joined = errors.Join(joined, a.redis.Close())
	}
	if a.database != nil {
		joined = errors.Join(joined, a.database.Close())
	}
	return joined
}
