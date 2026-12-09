package identityhttp

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/authcontext"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/ratelimit"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/response"
)

type Handler struct {
	portIn        *identityin.PortIn
	auth          *AuthMiddleware
	limiter       *ratelimit.Limiter
	loginAttempts *ratelimit.Limiter
	rateLimit     *config.RateLimitConfig
}

func NewHandler(
	portIn *identityin.PortIn,
	auth *AuthMiddleware,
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
		limiter:       limiter,
		loginAttempts: loginAttempts,
		rateLimit:     rateLimit,
	}
}

// RegisterRoutes mounts the Phase 1 identity endpoints on the supplied group
// (normally /api/v1).
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	authGroup := router.Group("/auth")

	authGroup.POST("/register", h.ipLimit("register", h.registerLimit()), h.register)
	authGroup.POST("/verify-email", h.ipLimit("verify-email", h.verifyEmailLimit()), h.verifyEmail)
	authGroup.POST("/resend-verification", h.ipLimit("resend-verification", h.resendVerificationLimit()), h.resendVerification)
	authGroup.POST("/login", h.ipLimit("login", h.loginLimit()), h.login)
	authGroup.POST("/refresh", h.ipLimit("refresh", h.refreshLimit()), h.refresh)
	authGroup.POST("/logout", h.ipLimit("logout", h.logoutLimit()), h.logout)
	authGroup.POST("/forgot-password", h.ipLimit("forgot-password", h.forgotPasswordLimit()), h.forgotPassword)
	authGroup.POST("/reset-password", h.ipLimit("reset-password", h.resetPasswordLimit()), h.resetPassword)

	protected := authGroup.Group("")
	protected.Use(h.auth.RequireUser())
	protected.POST("/select-tenant", h.selectTenant)
	protected.POST("/logout-all", h.logoutAll)
	protected.POST("/change-password", h.changePassword)

	me := router.Group("/me")
	me.Use(h.auth.RequireUser())
	me.GET("", h.getMe)
	me.PATCH("", h.updateMe)
	me.GET("/sessions", h.listSessions)
	me.DELETE("/sessions/:sessionID", h.revokeSession)
}

// Rate limit accessors tolerate a nil config so the handler remains usable in
// focused transport tests.
func (h *Handler) registerLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.RegisterLimit, window: h.rateLimit.RegisterWindow}
}

func (h *Handler) verifyEmailLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.VerifyEmailLimit, window: h.rateLimit.VerifyEmailWindow}
}

func (h *Handler) resendVerificationLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.ResendVerificationLimit, window: h.rateLimit.ResendVerificationWindow}
}

func (h *Handler) loginLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.LoginLimit, window: h.rateLimit.LoginWindow}
}

func (h *Handler) refreshLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.RefreshLimit, window: h.rateLimit.RefreshWindow}
}

func (h *Handler) logoutLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.LogoutLimit, window: h.rateLimit.LogoutWindow}
}

func (h *Handler) forgotPasswordLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.ForgotPasswordLimit, window: h.rateLimit.ForgotPasswordWindow}
}

func (h *Handler) resetPasswordLimit() limitSpec {
	if h.rateLimit == nil {
		return limitSpec{}
	}
	return limitSpec{limit: h.rateLimit.ResetPasswordLimit, window: h.rateLimit.ResetPasswordWindow}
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
		"login-attempt",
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

// bindJSON writes a 400 with field details and reports whether the body was
// accepted. Binding never reaches the use cases, so validation stays a
// transport concern.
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

// ─────────────────────────────────────────────────────────────
// Auth endpoints
// ─────────────────────────────────────────────────────────────

func (h *Handler) register(c *gin.Context) {
	var body registerRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	result, err := h.portIn.Register.Execute(c.Request.Context(), identityin.RegisterRequest{
		Email:       body.Email,
		Password:    body.Password,
		FirstName:   body.FirstName,
		LastName:    body.LastName,
		PhoneNumber: body.PhoneNumber,
		TenantName:  body.TenantName,
		IP:          ip,
		UserAgent:   userAgent,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "account created; verification email sent", http.StatusCreated, result)
}

func (h *Handler) verifyEmail(c *gin.Context) {
	var body verifyEmailRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	if err := h.portIn.VerifyEmail.Execute(c.Request.Context(), identityin.VerifyEmailRequest{
		Token:     body.Token,
		IP:        ip,
		UserAgent: userAgent,
	}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "email verified", http.StatusOK, nil)
}

func (h *Handler) resendVerification(c *gin.Context) {
	var body resendVerificationRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	if err := h.portIn.ResendVerification.Execute(
		c.Request.Context(),
		identityin.ResendVerificationRequest{
			Email:     body.Email,
			IP:        ip,
			UserAgent: userAgent,
		},
	); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "if the account exists, a verification email has been sent", http.StatusOK, nil)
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
	result, err := h.portIn.Login.Execute(c.Request.Context(), identityin.LoginRequest{
		Email:     body.Email,
		Password:  body.Password,
		TenantID:  body.TenantID,
		IP:        ip,
		UserAgent: userAgent,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "login successful", http.StatusOK, result)
}

func (h *Handler) selectTenant(c *gin.Context) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}
	var body selectTenantRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	result, err := h.portIn.SelectTenant.Execute(c.Request.Context(), identityin.SelectTenantRequest{
		UserID:       userID,
		TenantID:     body.TenantID,
		RefreshToken: body.RefreshToken,
		IP:           ip,
		UserAgent:    userAgent,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "tenant selected", http.StatusOK, result)
}

func (h *Handler) refresh(c *gin.Context) {
	var body refreshRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	result, err := h.portIn.Refresh.Execute(c.Request.Context(), identityin.RefreshRequest{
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
	if err := h.portIn.Logout.Execute(c.Request.Context(), identityin.LogoutRequest{
		RefreshToken: body.RefreshToken,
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
	if err := h.portIn.LogoutAll.Execute(c.Request.Context(), identityin.LogoutAllRequest{
		UserID: userID,
	}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "all sessions revoked", http.StatusOK, nil)
}

func (h *Handler) forgotPassword(c *gin.Context) {
	var body forgotPasswordRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	if err := h.portIn.ForgotPassword.Execute(
		c.Request.Context(),
		identityin.ForgotPasswordRequest{
			Email:     body.Email,
			IP:        ip,
			UserAgent: userAgent,
		},
	); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "if the account exists, a reset email has been sent", http.StatusOK, nil)
}

func (h *Handler) resetPassword(c *gin.Context) {
	var body resetPasswordRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	if err := h.portIn.ResetPassword.Execute(
		c.Request.Context(),
		identityin.ResetPasswordRequest{
			Token:     body.Token,
			Password:  body.Password,
			IP:        ip,
			UserAgent: userAgent,
		},
	); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "password reset", http.StatusOK, nil)
}

func (h *Handler) changePassword(c *gin.Context) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}
	var body changePasswordRequest
	if !bindJSON(c, &body) {
		return
	}
	ip, userAgent := requestMeta(c)
	if err := h.portIn.ChangePassword.Execute(
		c.Request.Context(),
		identityin.ChangePasswordRequest{
			UserID:          userID,
			CurrentPassword: body.CurrentPassword,
			NewPassword:     body.NewPassword,
			IP:              ip,
			UserAgent:       userAgent,
		},
	); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "password changed", http.StatusOK, nil)
}

// ─────────────────────────────────────────────────────────────
// Profile and session endpoints
// ─────────────────────────────────────────────────────────────

func (h *Handler) getMe(c *gin.Context) {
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

func (h *Handler) updateMe(c *gin.Context) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}
	var body updateMeRequest
	if !bindJSON(c, &body) {
		return
	}
	result, err := h.portIn.UpdateMe.Execute(c.Request.Context(), identityin.UpdateMeRequest{
		UserID:      userID,
		FirstName:   body.FirstName,
		LastName:    body.LastName,
		PhoneNumber: body.PhoneNumber,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "profile updated", http.StatusOK, result)
}

func (h *Handler) listSessions(c *gin.Context) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}
	result, err := h.portIn.ListSessions.Execute(
		c.Request.Context(), userID, currentSessionID(c),
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "sessions retrieved", http.StatusOK, result)
}

func (h *Handler) revokeSession(c *gin.Context) {
	userID, ok := authcontext.GetUserID(c)
	if !ok {
		response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
		return
	}
	sessionID := c.Param("sessionID")
	if err := h.portIn.RevokeSession.Execute(c.Request.Context(), userID, sessionID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, "session revoked", http.StatusOK, nil)
}
