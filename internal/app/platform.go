package app

import (
	"log/slog"

	jwtadapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/jwt"
	identityredis "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/redis"
	platformmodule "github.com/AppeiYA/attendance-system/internal/platform"
	platformhttp "github.com/AppeiYA/attendance-system/internal/platform/adapters/in/http"
	platformpostgres "github.com/AppeiYA/attendance-system/internal/platform/adapters/out/postgres"
	platformusecase "github.com/AppeiYA/attendance-system/internal/platform/usecase"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/generator"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/hasher"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
	"github.com/gin-gonic/gin"
)

func (a *App) InitiailizePlatform(
	cfg *config.Config,
	globalRepo db.GlobalRepository,
	infraRedis sharedredis.Client,
	jwtService *jwtadapter.Service,
	passwordHasher *hasher.PasswordHasher,
	ids *generator.IDGenerator,
	opaqueTokens *generator.TokenGenerator,
	ipLimiter *ratelimit.Limiter,
	apiGroup *gin.RouterGroup,
) error {
	platformUserRepository := platformpostgres.NewPlatformUserRepository(globalRepo)
	platformAuditRepository := platformpostgres.NewPlatformAuditRepository(globalRepo)
	platformSessions := identityredis.NewPlatformRefreshSessionRepository(
		infraRedis, cfg.Redis.KeyPrefix, cfg.Identity.PlatformRefreshTTL,
	)


	platformModule, err := platformmodule.NewModule(platformusecase.Dependencies{
		Users:        platformUserRepository,
		Sessions:     platformSessions,
		Tokens:      jwtService,
		Hasher:       passwordHasher,
		OpaqueTokens: opaqueTokens,
		IDs:          ids,
		Audit:        platformAuditRepository,
		Logger:       a.logger.With(slog.String("module", "platform")),
	})
	if err != nil {
		return err
	}
	a.platformModule = platformModule

	platformAllowlist, err := platformhttp.NewIPAllowlist(cfg.Platform.IPAllowlist)
	if err != nil {
		return err
	}
	platformAuth := platformhttp.NewAuthMiddleware(jwtService, platformUserRepository, platformSessions)
	a.platformAuth = platformAuth
	platformLoginLimiter := ratelimit.New(
		infraRedis, cfg.Redis.KeyPrefix, ratelimit.WithFailClosed(),
	)

	platformHandler := platformhttp.NewHandler(
		platformModule.PortIn,
		platformAuth,
		platformAllowlist,
		ipLimiter,
		platformLoginLimiter,
		&cfg.RateLimit,
	)

	platformHandler.RegisterRoutes(apiGroup)

	return nil
}