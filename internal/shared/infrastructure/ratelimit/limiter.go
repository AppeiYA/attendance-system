// Package ratelimit implements Redis-backed rate limiting with explicit
// scopes. The scope, not the caller, decides which identity is hashed into the
// key, so a tenant or user can never silently share a bucket with another.
package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/authcontext"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/response"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
	"github.com/gin-gonic/gin"
)

const fixedWindowLua = `
local count = redis.call("INCR", KEYS[1])
if count == 1 then
	redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
local ttl = redis.call("PTTL", KEYS[1])
return {count, ttl}
`

type Scope string

const (
	ScopeIP           Scope = "ip"
	ScopeTenant       Scope = "tenant"
	ScopeUser         Scope = "user"          // tenant + user
	ScopeLoginAttempt Scope = "login-attempt" // IP + email hash
)

var (
	// ErrNoTenantContext is returned by tenant and user scopes when the
	// context carries no tenant. It is the shared tenant error.
	ErrNoTenantContext = tenantctx.ErrNoTenantContext

	ErrNoUserContext = errors.New("ratelimit: no user in context")
	ErrInvalidScope  = errors.New("ratelimit: invalid scope")
	ErrInvalidName   = errors.New("ratelimit: invalid limiter name")
	ErrMissingInput  = errors.New("ratelimit: missing scope input")
	ErrInvalidLimit  = errors.New("ratelimit: limit and window must be positive")
)

// Input carries the values the scopes need. Tenant IDs are deliberately not
// accepted here: they are always read from the context.
type Input struct {
	IP     string
	UserID string
	Email  string
}

type Decision struct {
	Allowed    bool
	RetryAfter time.Duration
}

type Option func(*Limiter)

// WithFailOpen is the default: a Redis error lets the request through.
func WithFailOpen() Option {
	return func(l *Limiter) { l.failOpen = true }
}

// WithFailClosed makes a Redis error reject the request with 503. Login
// limiters should use this so an outage cannot hide a brute-force attempt.
func WithFailClosed() Option {
	return func(l *Limiter) { l.failOpen = false }
}

type Limiter struct {
	client    redis.Client
	keyPrefix string
	failOpen  bool
}

// New builds a limiter. keyPrefix is REDIS_KEY_PREFIX and is prepended to
// every rate-limit key. New fails open unless WithFailClosed is passed.
func New(client redis.Client, keyPrefix string, opts ...Option) *Limiter {
	l := &Limiter{
		client:    client,
		keyPrefix: keyPrefix,
		failOpen:  true,
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

// key is the single place where rate-limit keys are built.
func (l *Limiter) key(name string, scope Scope, value string) (string, error) {
	if name == "" || strings.ContainsRune(name, ':') ||
		strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("%w: %q", ErrInvalidName, name)
	}
	sum := sha256.Sum256([]byte(value))
	return l.keyPrefix + "rate-limit:" + name + ":" + string(scope) + ":" +
		hex.EncodeToString(sum[:]), nil
}

func (l *Limiter) scopeValue(ctx context.Context, scope Scope, in Input) (string, error) {
	switch scope {
	case ScopeIP:
		if in.IP == "" {
			return "", fmt.Errorf("%w: client IP", ErrMissingInput)
		}
		return in.IP, nil
	case ScopeTenant:
		tenantID, ok := tenantctx.FromContext(ctx)
		if !ok {
			return "", ErrNoTenantContext
		}
		return tenantID.String(), nil
	case ScopeUser:
		tenantID, ok := tenantctx.FromContext(ctx)
		if !ok {
			return "", ErrNoTenantContext
		}
		if in.UserID == "" {
			return "", fmt.Errorf("%w: user ID", ErrNoUserContext)
		}
		return tenantID.String() + ":" + in.UserID, nil
	case ScopeLoginAttempt:
		if in.IP == "" || in.Email == "" {
			return "", fmt.Errorf("%w: IP and email", ErrMissingInput)
		}
		email := strings.ToLower(strings.TrimSpace(in.Email))
		sum := sha256.Sum256([]byte(email))
		return in.IP + ":" + hex.EncodeToString(sum[:]), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidScope, scope)
	}
}

// Check resolves the scope from ctx/in, builds the key, and applies the
// fixed-window counter. Redis failures are returned to the caller; middleware
// decides whether to fail open or closed.
func (l *Limiter) Check(
	ctx context.Context,
	name string,
	scope Scope,
	in Input,
	limit int,
	window time.Duration,
) (Decision, error) {
	if limit <= 0 || window <= 0 {
		return Decision{}, ErrInvalidLimit
	}
	value, err := l.scopeValue(ctx, scope, in)
	if err != nil {
		return Decision{}, err
	}
	key, err := l.key(name, scope, value)
	if err != nil {
		return Decision{}, err
	}

	windowMillis := (window + time.Millisecond - 1) / time.Millisecond
	result, err := l.client.Eval(
		ctx, fixedWindowLua, []string{key}, windowMillis,
	)
	if err != nil {
		return Decision{}, err
	}
	tuple, ok := result.([]any)
	if !ok || len(tuple) < 2 {
		return Decision{}, fmt.Errorf("ratelimit: unexpected script reply %T", result)
	}
	count, ok := tuple[0].(int64)
	if !ok {
		return Decision{}, fmt.Errorf("ratelimit: unexpected count reply %T", tuple[0])
	}
	ttl, ok := tuple[1].(int64)
	if !ok {
		return Decision{}, fmt.Errorf("ratelimit: unexpected TTL reply %T", tuple[1])
	}
	if count > int64(limit) {
		seconds := (ttl + 999) / 1000
		if seconds < 1 {
			seconds = 1
		}
		return Decision{
			Allowed:    false,
			RetryAfter: time.Duration(seconds) * time.Second,
		}, nil
	}
	return Decision{Allowed: true}, nil
}

// handle turns a decision into an HTTP result. It reports whether the chain
// should continue.
func (l *Limiter) handle(c *gin.Context, decision Decision, err error) bool {
	if err != nil {
		slog.ErrorContext(
			c.Request.Context(),
			"rate limiter unavailable",
			slog.String("error.message", err.Error()),
		)
		if l.failOpen {
			return true
		}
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

func (l *Limiter) denyMissingIdentity(c *gin.Context) {
	response.Error(c, "unauthorized", http.StatusUnauthorized, nil)
}

// IPMiddleware is for pre-auth routes: it buckets by the client IP reported
// by Gin, whose trusted proxies are configured separately.
func (l *Limiter) IPMiddleware(name string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		decision, err := l.Check(
			c.Request.Context(), name, ScopeIP,
			Input{IP: c.ClientIP()}, limit, window,
		)
		if !l.handle(c, decision, err) {
			return
		}
		c.Next()
	}
}

// TenantMiddleware is for post-auth routes and buckets by tenant.
func (l *Limiter) TenantMiddleware(name string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		decision, err := l.Check(
			c.Request.Context(), name, ScopeTenant, Input{}, limit, window,
		)
		if err != nil && (errors.Is(err, ErrNoTenantContext) || errors.Is(err, ErrNoUserContext)) {
			l.denyMissingIdentity(c)
			return
		}
		if !l.handle(c, decision, err) {
			return
		}
		c.Next()
	}
}

// UserMiddleware is for post-auth routes and buckets by tenant + user.
func (l *Limiter) UserMiddleware(name string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authcontext.GetUserID(c)
		if !ok {
			l.denyMissingIdentity(c)
			return
		}
		decision, err := l.Check(
			c.Request.Context(), name, ScopeUser,
			Input{UserID: userID}, limit, window,
		)
		if err != nil && errors.Is(err, ErrNoTenantContext) {
			l.denyMissingIdentity(c)
			return
		}
		if !l.handle(c, decision, err) {
			return
		}
		c.Next()
	}
}

// LoginAttemptMiddleware buckets by IP + email hash. Build the limiter with
// WithFailClosed() for login routes. emailFrom supplies the submitted email.
func (l *Limiter) LoginAttemptMiddleware(
	name string,
	limit int,
	window time.Duration,
	emailFrom func(*gin.Context) (string, bool),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if emailFrom == nil {
			response.Error(c, "internal server error", http.StatusInternalServerError, nil)
			return
		}
		email, ok := emailFrom(c)
		if !ok {
			l.denyMissingIdentity(c)
			return
		}
		decision, err := l.Check(
			c.Request.Context(), name, ScopeLoginAttempt,
			Input{IP: c.ClientIP(), Email: email}, limit, window,
		)
		if err != nil && errors.Is(err, ErrMissingInput) {
			l.denyMissingIdentity(c)
			return
		}
		if !l.handle(c, decision, err) {
			return
		}
		c.Next()
	}
}
