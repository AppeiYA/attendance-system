package identityout

import (
	"context"
	"time"
)

type EmailType string

const (
	EmailTypeVerification EmailType = "verification"
	EmailTypePasswordReset EmailType = "password_reset"
)

// EmailMessage carries the data needed to enqueue a one-time identity email.
type EmailMessage struct {
	To        string    `json:"to"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// EmailTask is the serialized delivery payload consumed by the email worker.
type EmailTask struct {
	To        string    `json:"to"`
	ActionURL string    `json:"action_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// EmailEnqueuer queues identity emails for asynchronous delivery.
type EmailEnqueuer interface {
	Enqueue(ctx context.Context, emailType EmailType, message EmailMessage) error
}
