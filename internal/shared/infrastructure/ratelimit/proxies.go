package ratelimit

import (
	"errors"
	"net"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/gin-gonic/gin"
)

// NewEngine creates a Gin engine with trusted proxies taken from config.
// Gin trusts every proxy by default, so engines should be built here (or
// ConfigureTrustedProxies must be called) before any IP-based limiter runs.
func NewEngine(cfg config.RateLimitConfig) (*gin.Engine, error) {
	engine := gin.New()
	if err := ConfigureTrustedProxies(engine, cfg.TrustedProxies); err != nil {
		return nil, err
	}
	return engine, nil
}

// ConfigureTrustedProxies applies TRUSTED_PROXIES to a Gin engine. Gin trusts
// every proxy by default; an empty config list must explicitly mean "trust
// none", so a client cannot spoof its IP with X-Forwarded-For.
func ConfigureTrustedProxies(engine *gin.Engine, proxies []string) error {
	if engine == nil {
		return errors.New("ratelimit: nil gin engine")
	}
	if len(proxies) == 0 {
		return engine.SetTrustedProxies(nil)
	}
	for _, proxy := range proxies {
		if _, _, err := net.ParseCIDR(normalizeCIDR(proxy)); err != nil {
			return err
		}
	}
	return engine.SetTrustedProxies(proxies)
}

// ConfigureTrustedProxiesFromConfig is the config-driven form used at startup
// with cfg.RateLimit.TrustedProxies.
func ConfigureTrustedProxiesFromConfig(
	engine *gin.Engine,
	cfg config.RateLimitConfig,
) error {
	return ConfigureTrustedProxies(engine, cfg.TrustedProxies)
}

func normalizeCIDR(value string) string {
	if _, _, err := net.ParseCIDR(value); err == nil {
		return value
	}
	ip := net.ParseIP(value)
	if ip == nil {
		return value
	}
	if ip.To4() != nil {
		return value + "/32"
	}
	return value + "/128"
}
