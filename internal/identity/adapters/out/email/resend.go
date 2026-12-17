package emailadapter

import (
	"context"
	"fmt"
	"time"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/email/resend"
)

type ResendSender struct {
	client *resend.Client
}

func NewResendSender(client *resend.Client) *ResendSender {
	return &ResendSender{client: client}
}

func (r *ResendSender) SendVerificationEmail(ctx context.Context, to, actionURL string, expiresAt time.Time) error {
	return r.sendAction(ctx, to, "Verify your email", "Verify your email by visiting", actionURL, expiresAt)
}

func (r *ResendSender) SendPasswordResetEmail(ctx context.Context, to, actionURL string, expiresAt time.Time) error {
	return r.sendAction(ctx, to, "Reset your password", "Reset your password by visiting", actionURL, expiresAt)
}

func (r *ResendSender) SendInvitationEmail(ctx context.Context, to, actionURL string, expiresAt time.Time) error {
	return r.sendAction(ctx, to, "You have been invited", "Accept your employee invitation by visiting", actionURL, expiresAt)
}

func (r *ResendSender) sendAction(ctx context.Context, to, subject, lead, actionURL string, expiresAt time.Time) error {
	_, err := r.client.Send(ctx, resend.Message{
		To:      []string{to},
		Subject: subject,
		Text: fmt.Sprintf("%s %s. This link expires at %s.",
			lead, actionURL, expiresAt.Format(time.RFC1123)),
	})
	return err
}
