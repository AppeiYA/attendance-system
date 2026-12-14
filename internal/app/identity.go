package app

import (
	"fmt"
	"log/slog"

	identitymodule "github.com/AppeiYA/attendance-system/internal/identity"
	identityhttp "github.com/AppeiYA/attendance-system/internal/identity/adapters/in/http"
	jwtadapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/jwt"
	identitypostgres "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/postgres"
	identityredis "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/redis"
	identityworkeradapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/worker"
	identityusecase "github.com/AppeiYA/attendance-system/internal/identity/usecase"
	sharedasynq "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/generator"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/hasher"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
	"github.com/gin-gonic/gin"
)

func (a *App) InitializeIdentity(
	cfg *config.Config,
	globalRepo db.GlobalRepository,
	infraRedis sharedredis.Client,
	transactions *db.GlobalTransactionManager,
	passwordHasher *hasher.PasswordHasher,
	jwtService *jwtadapter.Service,
	asynqQueue *sharedasynq.AsynqQueue,
	ids *generator.IDGenerator,
	opaqueTokens *generator.TokenGenerator,
	ipLimiter *ratelimit.Limiter,
	apiGroup *gin.RouterGroup,
	) error {
	userRepository := identitypostgres.NewUserRepository(globalRepo)
	tenantRepository := identitypostgres.NewTenantRepository(globalRepo)
	verificationTokens := identitypostgres.NewVerificationTokenRepository(globalRepo)
	passwordResetTokens := identitypostgres.NewPasswordResetTokenRepository(globalRepo)

	userSessions := identityredis.NewRefreshSessionRepository(
		infraRedis, cfg.Redis.KeyPrefix, cfg.Identity.UserRefreshTTL, cfg.Identity.MaxActiveSessions,
	)
	emailEnqueuer := identityworkeradapter.NewEmailEnqueuer(asynqQueue, cfg.Frontend)

	identityModule, err := identitymodule.NewModule(
		identityusecase.Config{
			VerificationTokenTTL:         cfg.Identity.VerificationTokenTTL,
			VerificationResendCooldown:   cfg.Identity.VerificationResendCooldown,
			PasswordResetTokenTTL:        cfg.Identity.PasswordResetTokenTTL,
			PasswordResetRequestCooldown: cfg.Identity.PasswordResetRequestCooldown,
			PasswordResetMaxPerHour:      cfg.Identity.PasswordResetMaxPerHour,
			MaxActiveSessions:            cfg.Identity.MaxActiveSessions,
			CleanupRetention:             cfg.Identity.CleanupRetention,
		},
		identityusecase.Dependencies{
			Users:               userRepository,
			Tenants:             tenantRepository,
			VerificationTokens:  verificationTokens,
			PasswordResetTokens: passwordResetTokens,
			Sessions:            userSessions,
			Tokens:              jwtService,
			Hasher:              passwordHasher,
			OpaqueTokens:        opaqueTokens,
			IDs:                 ids,
			EmailEnqueuer:       emailEnqueuer,
			Transactions:        transactions,
			Logger:              a.logger.With(slog.String("module", "identity")),
		},
	)
	if err != nil {
		return err
	}

	a.identityModule = identityModule

	identityAuth := identityhttp.NewAuthMiddleware(jwtService, userRepository, userSessions)
	a.identityAuth = identityAuth
	
	loginAttemptLimiter := ratelimit.New(
		infraRedis, cfg.Redis.KeyPrefix, ratelimit.WithFailClosed(),
	)

	identityHandler := identityhttp.NewHandler(
		identityModule.PortIn,
		identityAuth,
		ipLimiter,
		loginAttemptLimiter,
		&cfg.RateLimit,
	)

	if apiGroup == nil {
		return fmt.Errorf("Nil API group from router initiailization")
	}

	identityHandler.RegisterRoutes(apiGroup)

	return nil
}