package employeeout

import (
	"context"
	"time"
)

// InvitationEmailSender delivers an already-built invitation action link. It
// is used by the background worker, not by the use cases directly.
type InvitationEmailSender interface {
	SendInvitationEmail(ctx context.Context, to, actionURL string, expiresAt time.Time) error
}
