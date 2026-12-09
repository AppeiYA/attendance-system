package platformhttp

import (
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/authcontext"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/response"
)

const sessionIDContextKey = "platform.session_id"

// AuthMiddleware authenticates platform access tokens. User tokens are
// rejected by ValidatePlatformToken because they carry a different audience
// and token type. Active session membership in Redis is verified so logout and
// session revocation invalidate already-issued access tokens immediately.
type AuthMiddleware struct {
	accessTokens platformout.AccessTokenService
	users        platformout.PlatformUsersRepository
	sessions     platformout.RefreshSessionRepository
}

func NewAuthMiddleware(
	accessTokens platformout.AccessTokenService,
	users platformout.PlatformUsersRepository,
	sessions platformout.RefreshSessionRepository,
) *AuthMiddleware {
	return &AuthMiddleware{
		accessTokens: accessTokens,
		users:        users,
		sessions:     sessions,
	}
}

func (m *AuthMiddleware) RequirePlatform() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c)
		if !ok {
			response.Error(c, "missing or invalid authorization header", http.StatusUnauthorized, nil)
			c.Abort()
			return
		}

		claims, err := m.accessTokens.ValidatePlatformToken(c.Request.Context(), token)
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
			user, err := m.users.GetByID(c.Request.Context(), claims.Subject)
			if err != nil || !user.IsActive() {
				response.Error(c, "invalid or expired access token", http.StatusUnauthorized, nil)
				c.Abort()
				return
			}
		}

		authcontext.SetUser(c, claims.Subject, "platform")
		c.Set(sessionIDContextKey, claims.SessionID)

		c.Next()
	}
}

// IPAllowlist restricts the platform routes to the configured addresses and
// networks. An empty list disables the restriction.
type IPAllowlist struct {
	networks  []*net.IPNet
	addresses []net.IP
}

// NewIPAllowlist parses the configured entries. Parsing happens at startup so
// a typo is a configuration error rather than a silently open door.
func NewIPAllowlist(entries []string) (*IPAllowlist, error) {
	allowlist := &IPAllowlist{}
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if _, network, err := net.ParseCIDR(entry); err == nil {
			allowlist.networks = append(allowlist.networks, network)
			continue
		}
		address := net.ParseIP(entry)
		if address == nil {
			return nil, &net.AddrError{Err: "not an IP address or CIDR network", Addr: entry}
		}
		allowlist.addresses = append(allowlist.addresses, address)
	}
	return allowlist, nil
}

func (a *IPAllowlist) Enabled() bool {
	return a != nil && (len(a.networks) > 0 || len(a.addresses) > 0)
}

func (a *IPAllowlist) allows(ip net.IP) bool {
	if ip == nil {
		return false
	}
	for _, address := range a.addresses {
		if address.Equal(ip) {
			return true
		}
	}
	for _, network := range a.networks {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// Middleware rejects requests from outside the allowlist. It is a no-op when
// no allowlist is configured.
func (a *IPAllowlist) Middleware() gin.HandlerFunc {
	if !a.Enabled() {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		if !a.allows(net.ParseIP(c.ClientIP())) {
			response.Error(c, "forbidden", http.StatusForbidden, nil)
			c.Abort()
			return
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
