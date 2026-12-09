// Package identityredis stores refresh sessions in Redis.
//
// Sessions are ephemeral: Redis is the source of truth, so losing Redis data
// requires users to authenticate again. Access tokens are short-lived and carry
// a session ID whose presence in Redis is checked on authenticated requests so
// revoking a session invalidates its access tokens immediately.
package identityredis

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
)

const (
	refreshKeyBase         = "identity:refresh:"
	platformRefreshKeyBase = "platform:refresh:"
)

type RefreshSessionRepository struct {
	client sharedredis.Client
	base   string
	ttl    time.Duration
}

var _ identityout.RefreshSessionRepository = (*RefreshSessionRepository)(nil)

func NewRefreshSessionRepository(
	client sharedredis.Client,
	keyPrefix string,
	ttl time.Duration,
) *RefreshSessionRepository {
	return &RefreshSessionRepository{
		client: client,
		base:   keyPrefix + refreshKeyBase,
		ttl:    ttl,
	}
}

// NewPlatformRefreshSessionRepository stores platform refresh sessions under
// a separate key namespace. Sharing a namespace with tenant users would let a
// session identifier collide across the two identity spaces.
func NewPlatformRefreshSessionRepository(
	client sharedredis.Client,
	keyPrefix string,
	ttl time.Duration,
) *RefreshSessionRepository {
	return &RefreshSessionRepository{
		client: client,
		base:   keyPrefix + platformRefreshKeyBase,
		ttl:    ttl,
	}
}

func (r *RefreshSessionRepository) tokenKey(hash string) string  { return r.base + "token:" + hash }
func (r *RefreshSessionRepository) sessionKey(id string) string  { return r.base + "session:" + id }
func (r *RefreshSessionRepository) userKey(userID string) string { return r.base + "user:" + userID }
func (r *RefreshSessionRepository) usedKey(hash string) string   { return r.base + "used:" + hash }

func (r *RefreshSessionRepository) ttlMillis() int64 {
	return r.ttl.Milliseconds()
}

func (r *RefreshSessionRepository) Create(
	ctx context.Context,
	session identityout.CreateRefreshSession,
) error {
	if session.SessionID == "" || session.UserID == "" || session.TokenHash == "" {
		return identityout.ErrRefreshSessionStore
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	tenantID := ""
	if session.TenantID != uuid.Nil {
		tenantID = session.TenantID.String()
	}

	_, err := r.client.Eval(
		ctx,
		createScript,
		[]string{
			r.tokenKey(session.TokenHash),
			r.sessionKey(session.SessionID),
			r.userKey(session.UserID),
		},
		session.SessionID,
		session.UserID,
		tenantID,
		now,
		now,
		session.UserAgent,
		session.IP,
		session.AuthVersion,
		r.ttlMillis(),
		session.TokenHash,
	)
	if err != nil {
		return identityout.ErrRefreshSessionStore
	}
	return nil
}

func (r *RefreshSessionRepository) Rotate(
	ctx context.Context,
	oldTokenHash, newTokenHash string,
) (*identityout.RefreshSession, error) {
	if oldTokenHash == "" || newTokenHash == "" {
		return nil, identityout.ErrRefreshSessionNotFound
	}

	result, err := r.client.Eval(
		ctx,
		rotateScript,
		[]string{r.tokenKey(oldTokenHash)},
		r.base,
		oldTokenHash,
		newTokenHash,
		r.ttlMillis(),
		time.Now().UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return nil, identityout.ErrRefreshSessionStore
	}

	values, ok := toStringSlice(result)
	if !ok || len(values) == 0 {
		return nil, identityout.ErrRefreshSessionStore
	}

	switch values[0] {
	case "missing":
		return nil, identityout.ErrRefreshSessionNotFound
	case "reused":
		return nil, identityout.ErrRefreshSessionReused
	case "ok":
		if len(values) < 9 {
			return nil, identityout.ErrRefreshSessionStore
		}
		tenantID := uuid.Nil
		if values[3] != "" {
			tenantID, err = uuid.Parse(values[3])
			if err != nil {
				return nil, identityout.ErrRefreshSessionStore
			}
		}
		authVersion, err := strconv.ParseInt(values[8], 10, 64)
		if err != nil || authVersion < 0 {
			return nil, identityout.ErrRefreshSessionStore
		}
		return &identityout.RefreshSession{
			SessionID:   values[1],
			UserID:      values[2],
			TenantID:    tenantID,
			AuthVersion: authVersion,
		}, nil
	default:
		return nil, identityout.ErrRefreshSessionStore
	}
}

func (r *RefreshSessionRepository) Revoke(ctx context.Context, tokenHash string) error {
	if tokenHash == "" {
		return identityout.ErrRefreshSessionNotFound
	}

	result, err := r.client.Eval(
		ctx,
		revokeScript,
		[]string{r.tokenKey(tokenHash)},
		tokenHash,
		r.base,
		r.ttlMillis(),
	)
	if err != nil {
		return identityout.ErrRefreshSessionStore
	}

	values, ok := toStringSlice(result)
	if !ok || len(values) == 0 {
		return identityout.ErrRefreshSessionStore
	}
	switch values[0] {
	case "ok", "reused":
		return nil
	case "missing":
		return identityout.ErrRefreshSessionNotFound
	default:
		return identityout.ErrRefreshSessionStore
	}
}

func (r *RefreshSessionRepository) RevokeAll(ctx context.Context, userID string) error {
	_, err := r.client.Eval(
		ctx,
		revokeAllScript,
		[]string{r.userKey(userID)},
		r.base,
		r.ttlMillis(),
	)
	if err != nil {
		return identityout.ErrRefreshSessionStore
	}
	return nil
}

func (r *RefreshSessionRepository) RevokeSession(
	ctx context.Context,
	userID, sessionID string,
) error {
	result, err := r.client.Eval(
		ctx,
		revokeSessionScript,
		[]string{r.sessionKey(sessionID), r.userKey(userID)},
		r.base,
		userID,
		sessionID,
		r.ttlMillis(),
	)
	if err != nil {
		return identityout.ErrRefreshSessionStore
	}

	values, ok := toStringSlice(result)
	if !ok || len(values) == 0 {
		return identityout.ErrRefreshSessionStore
	}
	switch values[0] {
	case "ok":
		return nil
	case "missing", "forbidden":
		return identityout.ErrRefreshSessionNotFound
	default:
		return identityout.ErrRefreshSessionStore
	}
}

func (r *RefreshSessionRepository) IsSessionActive(
	ctx context.Context,
	sessionID string,
) (bool, error) {
	if sessionID == "" {
		return false, nil
	}
	_, err := r.client.Get(ctx, r.sessionKey(sessionID))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, goredis.Nil) {
		return false, nil
	}
	return false, identityout.ErrRefreshSessionStore
}

func (r *RefreshSessionRepository) List(
	ctx context.Context,
	userID string,
) ([]identityout.RefreshSessionInfo, error) {
	result, err := r.client.Eval(
		ctx,
		listScript,
		[]string{r.userKey(userID)},
		r.base,
	)
	if err != nil {
		return nil, identityout.ErrRefreshSessionStore
	}

	rows, ok := result.([]any)
	if !ok {
		// An empty Lua array may be decoded as an empty slice; treat any
		// non-error, non-array reply as no sessions.
		return []identityout.RefreshSessionInfo{}, nil
	}

	sessions := make([]identityout.RefreshSessionInfo, 0, len(rows))
	for _, rawRow := range rows {
		values, ok := toStringSlice(rawRow)
		if !ok || len(values) < 6 {
			continue
		}
		tenantID := uuid.Nil
		if values[1] != "" {
			tenantID, err = uuid.Parse(values[1])
			if err != nil {
				continue
			}
		}
		createdAt, err := time.Parse(time.RFC3339Nano, values[2])
		if err != nil {
			continue
		}
		lastUsedAt, err := time.Parse(time.RFC3339Nano, values[3])
		if err != nil {
			continue
		}
		sessions = append(sessions, identityout.RefreshSessionInfo{
			SessionID:  values[0],
			TenantID:   tenantID,
			CreatedAt:  createdAt,
			LastUsedAt: lastUsedAt,
			UserAgent:  values[4],
			IP:         values[5],
		})
	}

	// Newest first so the UI shows the current session near the top.
	for i := 0; i < len(sessions); i++ {
		for j := i + 1; j < len(sessions); j++ {
			if sessions[j].CreatedAt.After(sessions[i].CreatedAt) {
				sessions[i], sessions[j] = sessions[j], sessions[i]
			}
		}
	}
	return sessions, nil
}

func toStringSlice(value any) ([]string, bool) {
	raw, ok := value.([]any)
	if !ok {
		return nil, false
	}
	values := make([]string, 0, len(raw))
	for _, item := range raw {
		switch typed := item.(type) {
		case string:
			values = append(values, typed)
		case int64:
			values = append(values, strconv.FormatInt(typed, 10))
		case nil:
			values = append(values, "")
		default:
			return nil, false
		}
	}
	return values, true
}
