package domain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

// AuditEventType identifies a platform action. The value is stored verbatim.
type AuditEventType string

const (
	AuditLoginSucceeded AuditEventType = "platform.login.succeeded"
	AuditLoginFailed    AuditEventType = "platform.login.failed"
	AuditTokenRefreshed AuditEventType = "platform.token.refreshed"
	AuditLoggedOut      AuditEventType = "platform.session.logged_out"
	AuditLoggedOutAll   AuditEventType = "platform.session.logged_out_all"
)

var (
	ErrInvalidAuditID        = customerrors.NewInternalServerError("invalid platform audit id")
	ErrInvalidAuditEventType = customerrors.NewInternalServerError("invalid platform audit event type")
)

// AuditLog is an append-only record of a platform action. It never carries a
// password or a raw token.
type AuditLog struct {
	id         string
	actorID    string
	actorEmail string
	eventType  AuditEventType
	ipAddress  string
	userAgent  string
	metadata   map[string]string
	createdAt  time.Time
}

func NewAuditLog(
	id string,
	eventType AuditEventType,
	actorID, actorEmail, ipAddress, userAgent string,
	metadata map[string]string,
) (*AuditLog, error) {
	if id == "" || !strings.HasPrefix(id, shareddomain.PlatformAuditIDPrefix+"-") {
		return nil, ErrInvalidAuditID
	}
	if strings.TrimSpace(string(eventType)) == "" {
		return nil, ErrInvalidAuditEventType
	}
	return &AuditLog{
		id:         id,
		actorID:    actorID,
		actorEmail: actorEmail,
		eventType:  eventType,
		ipAddress:  truncate(ipAddress, 45),
		userAgent:  truncate(userAgent, 512),
		metadata:   metadata,
		createdAt:  time.Now().UTC(),
	}, nil
}

func (a *AuditLog) ID() string                  { return a.id }
func (a *AuditLog) ActorID() string             { return a.actorID }
func (a *AuditLog) ActorEmail() string          { return a.actorEmail }
func (a *AuditLog) EventType() AuditEventType   { return a.eventType }
func (a *AuditLog) IPAddress() string           { return a.ipAddress }
func (a *AuditLog) UserAgent() string           { return a.userAgent }
func (a *AuditLog) Metadata() map[string]string { return a.metadata }
func (a *AuditLog) CreatedAt() time.Time        { return a.createdAt }

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}
