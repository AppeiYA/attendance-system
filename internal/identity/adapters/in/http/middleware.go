package identityhttp

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/authcontext"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/response"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
)

const sessionIDContextKey = "identity.session_id"

// AuthMiddleware authenticates user access tokens. Platform tokens are
// rejected by ValidateUserToken because they carry a different audience and
// token type. Active session membership in Redis is verified so logout and
// session revocation invalidate already-issued access tokens immediately.
type AuthMiddleware struct {
	accessTokens identityout.AccessTokenService
	users        identityout.UsersRepository
	sessions     identityout.RefreshSessionRepository
}

func NewAuthMiddleware(
	accessTokens identityout.AccessTokenService,
	users identityout.UsersRepository,
	sessions identityout.RefreshSessionRepository,
) *AuthMiddleware {
	return &AuthMiddleware{
		accessTokens: accessTokens,
		users:        users,
		sessions:     sessions,
	}
}

func (m *AuthMiddleware) RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c)
		if !ok {
			response.Error(c, "missing or invalid authorization header", http.StatusUnauthorized, nil)
			c.Abort()
			return
		}

		claims, err := m.accessTokens.ValidateUserToken(c.Request.Context(), token)
		if err != nil {
			response.Error(c, "invalid or expired access token", http.StatusUnauthorized, nil)
			c.Abort()
			return
		}

		if m.sessions != nil {
			active, err := m.sessions.IsSessionActive(c.Request.Context(), claims.SessionID)
			if err != nil {
				response.Error(c, "service unavailable", http.StatusServiceUnavailable, nil)
				c.Abort()
				return
			}
			if !active {
				response.Error(c, "invalid or expired access token", http.StatusUnauthorized, nil)
				c.Abort()
				return
			}
		}

		if m.users != nil {
			user, err := m.users.GetUserByID(c.Request.Context(), claims.Subject)
			if err != nil || !user.IsActive() || claims.AuthVersion != user.AuthVersion() {
				response.Error(c, "invalid or expired access token", http.StatusUnauthorized, nil)
				c.Abort()
				return
			}
		}

		authcontext.SetUser(c, claims.Subject, claims.Role)
		c.Set(sessionIDContextKey, claims.SessionID)

		if claims.TenantID != uuid.Nil {
			c.Request = c.Request.WithContext(
				tenantctx.WithTenant(c.Request.Context(), claims.TenantID),
			)
		}

		c.Next()
	}
}

func bearerToken(c *gin.Context) (string, bool) {
	header := c.GetHeader("Authorization")
	if header == "" {
		return "", false
	}
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}
	return token, true
}

func currentSessionID(c *gin.Context) string {
	value, ok := c.Get(sessionIDContextKey)
	if !ok {
		return ""
	}
	sessionID, _ := value.(string)
	return sessionID
}
