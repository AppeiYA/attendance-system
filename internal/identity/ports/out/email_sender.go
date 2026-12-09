package identityout

import (
	"context"
	"time"
)

// EmailSender delivers verification and reset links. The implementation is a
// port so production can use an email provider while tests capture payloads.
type EmailSender interface {
	SendVerificationEmail(ctx context.Context, to, actionURL string, expiresAt time.Time) error
	SendPasswordResetEmail(ctx context.Context, to, actionURL string, expiresAt time.Time) error
}
