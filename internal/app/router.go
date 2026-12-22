package app

import (
	"net/http"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/logger"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	"github.com/gin-gonic/gin"
)

func (a *App) InitializeRouter() (*gin.RouterGroup, error) {
	router := gin.New()
	// Gin trusts every proxy by default. Applying the configured trust list
	// explicitly keeps X-Forwarded-For from spoofing the client IP used by
	// the rate limiters and the platform allowlist.
	if err := ratelimit.ConfigureTrustedProxiesFromConfig(router, a.config.RateLimit); err != nil {
		return nil, err
	}
	router.Use(logger.GinLogger(a.logger), logger.GinRecovery(a.logger))

	api := router.Group(a.config.API.BaseURL)

	api.GET("/healthz", func(c *gin.Context) {
		if err := a.database.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "database": "down"})
			return
		}
		if err := a.redis.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "redis": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	a.router = router
	return api, nil
}
