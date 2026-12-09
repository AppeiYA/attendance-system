package platformhttp

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/authcontext"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/response"
)

type Handler struct {
	portIn        *platformin.PortIn
	auth          *AuthMiddleware
	allowlist     *IPAllowlist
	limiter       *ratelimit.Limiter
	loginAttempts *ratelimit.Limiter
	rateLimit     *config.RateLimitConfig
}

func NewHandler(
	portIn *platformin.PortIn,
	auth *AuthMiddleware,
	allowlist *IPAllowlist,
	limiter *ratelimit.Limiter,
	loginAttempts *ratelimit.Limiter,
	rateLimit *config.RateLimitConfig,
) *Handler {
	if loginAttempts == nil {
		loginAttempts = limiter
	}
	return &Handler{
		portIn:        portIn,
		auth:          auth,
		allowlist:     allowlist,
		limiter:       limiter,
		loginAttempts: loginAttempts,
		rateLimit:     rateLimit,
	}
}

// RegisterRoutes mounts the platform endpoints on the supplied group (normally
// /api/v1), producing /api/v1/platform/auth/... paths. The IP allowlist is
// applied to the whole platform group, before authentication.
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	platform := router.Group("/platform")
	platform.Use(h.allowlist.Middleware())

	authGroup := platform.Group("/auth")
	authGroup.POST("/login", h.ipLimit("platform-login", h.loginLimit()), h.login)
	authGroup.POST("/refresh", h.ipLimit("platform-refresh", h.refreshLimit()), h.refresh)
	authGroup.POST("/logout", h.ipLimit("platform-logout", h.logoutLimit()), h.logout)

	protected := authGroup.Group("")
	protected.Use(h.auth.RequirePlatform())
	protected.GET("/me", h.me)
	protected.POST("/logout-all", h.logoutAll)
}

// Rate limit accessors tolerate a nil config so the handler remains usable in
// focused transport tests.
func (h *Handler) loginLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.PlatformLoginLimit, window: h.rateLimit.PlatformLoginWindow}
}

func (h *Handler) refreshLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.PlatformRefreshLimit, window: h.rateLimit.PlatformRefreshWindow}
}

func (h *Handler) logoutLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.PlatformLogoutLimit, window: h.rateLimit.PlatformLogoutWindow}
}

type limitSpec struct {
	limit  int
	window time.Duration
}

func (h *Handler) ipLimit(name string, spec limitSpec) gin.HandlerFunc {
	if h.limiter == nil || spec.limit <= 0 || spec.window <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	return h.limiter.IPMiddleware(name, spec.limit, spec.window)
}

// checkLoginAttempt applies the IP + email bucket before expensive login work.
// It returns false after it has written a 429 or 503, in which case the caller
// must not proceed with login.
func (h *Handler) checkLoginAttempt(c *gin.Context, email string) bool {
	spec := h.loginLimit()
	if h.loginAttempts == nil || spec.limit <= 0 || spec.window <= 0 {
		return true
	}
	decision, err := h.loginAttempts.Check(
		c.Request.Context(),
		"platform-login-attempt",
		ratelimit.ScopeLoginAttempt,
		ratelimit.Input{IP: c.ClientIP(), Email: email},
		spec.limit,
		spec.window,
	)
	if err != nil {
		response.Error(c, "service unavailable", http.StatusServiceUnavailable, nil)
		return false
	}
	if !decision.Allowed {
		c.Header("Retry-After", strconv.FormatInt(int64(decision.RetryAfter/time.Second), 10))
		response.Error(c, "too many requests", http.StatusTooManyRequests, nil)
		return false
	}
	return true
}

func requestMeta(c *gin.Context) (string, string) {
	return c.ClientIP(), c.Request.UserAgent()
}

func bindJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		response.ErrorWithDetails(
			c,
			"validation_error",
			"invalid request body",
			http.StatusBadRequest,
			response.ValidationErrors(err),
		)
		return false
	}
	return true
}

func (h *Handler) login(c *gin.Context) {
	var body loginRequest
	if !bindJSON(c, &body) {
		return
	}
	if !h.checkLoginAttempt(c, body.Email) {
		return
	}
	ip, userAgent := requestMeta(c)
	result, err := h.portIn.Login.Execute(c.Request.Context(), platformin.LoginRequest{
		Email:     body.Email,
		Password:  body.Password,
		IP:        ip,
		UserAgent: userAgent,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "login successful", http.StatusOK, result)
}

func (h *Handler) refresh(c *gin.Context) {
	var body refreshRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	result, err := h.portIn.Refresh.Execute(c.Request.Context(), platformin.RefreshRequest{
		RefreshToken: body.RefreshToken,
		IP:           ip,
		UserAgent:    userAgent,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "token refreshed", http.StatusOK, result)
}

func (h *Handler) logout(c *gin.Context) {
	var body logoutRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	if err := h.portIn.Logout.Execute(c.Request.Context(), platformin.LogoutRequest{
		RefreshToken: body.RefreshToken,
		IP:           ip,
		UserAgent:    userAgent,
	}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "logged out", http.StatusOK, nil)
}

func (h *Handler) logoutAll(c *gin.Context) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}
	ip, userAgent := requestMeta(c)
	if err := h.portIn.LogoutAll.Execute(c.Request.Context(), platformin.LogoutAllRequest{
		UserID:    userID,
		IP:        ip,
		UserAgent: userAgent,
	}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "all sessions revoked", http.StatusOK, nil)
}

func (h *Handler) me(c *gin.Context) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}
	result, err := h.portIn.GetMe.Execute(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "profile retrieved", http.StatusOK, result)
}
