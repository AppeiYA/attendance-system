package emailadapter

import (
	"context"
	"log/slog"
	"time"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

// NoopSender is the development fallback when no provider is configured. It
// records that a message would have been sent but never logs the link or
// recipient, so development output cannot leak a reusable secret.
type NoopSender struct {
	logger *slog.Logger
}

var _ identityout.EmailSender = (*NoopSender)(nil)

func NewNoopSender(logger *slog.Logger) *NoopSender {
	if logger == nil {
		logger = slog.Default()
	}
	return &NoopSender{logger: logger}
}

func (s *NoopSender) SendVerificationEmail(
	ctx context.Context,
	_ string,
	_ string,
	expiresAt time.Time,
) error {
	s.logger.InfoContext(ctx, "verification email not delivered (noop sender)",
		slog.Time("expires_at", expiresAt))
	return nil
}

func (s *NoopSender) SendPasswordResetEmail(
	ctx context.Context,
	_ string,
	_ string,
	expiresAt time.Time,
) error {
	s.logger.InfoContext(ctx, "password reset email not delivered (noop sender)",
		slog.Time("expires_at", expiresAt))
	return customerrors.NewServiceUnavailableError("password reset email delivery is not configured")
}

func (s *NoopSender) SendInvitationEmail(
	ctx context.Context,
	_ string,
	_ string,
	expiresAt time.Time,
) error {
	s.logger.InfoContext(ctx, "invitation email not delivered (noop sender)",
		slog.Time("expires_at", expiresAt))
	return nil
}
