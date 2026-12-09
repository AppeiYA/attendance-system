package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
)

type EmailHandler struct {
	logger      *slog.Logger
	emailSender identityout.EmailSender
}

func NewEmailHandler(
	emailSender identityout.EmailSender,
	logger *slog.Logger,
) (*EmailHandler, error) {
	if emailSender == nil {
		return nil, fmt.Errorf("email handler: sender is required")
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &EmailHandler{logger: logger, emailSender: emailSender}, nil
}

func (h *EmailHandler) Register(r asynq_.Registry) {
    asynq_.Handle(r, verificationTask, h.handleVerification)
    asynq_.Handle(r, passwordResetTask, h.handlePasswordReset)
}

func (h *EmailHandler) handleVerification(ctx context.Context, p identityout.EmailTask) error {
    if h.expired(ctx, p, verificationTask) {
        return nil
    }
    if err := h.emailSender.SendVerificationEmail(ctx, p.To, p.ActionURL, p.ExpiresAt); err != nil {
        return fmt.Errorf("send %s email: %w", verificationTask.TypeName(), err)
    }
    h.logger.InfoContext(ctx, "email task processed", "type", verificationTask.TypeName())
    return nil
}

func (h *EmailHandler) handlePasswordReset(ctx context.Context, p identityout.EmailTask) error {
    if h.expired(ctx, p, passwordResetTask) {
        return nil
    }
    if err := h.emailSender.SendPasswordResetEmail(ctx, p.To, p.ActionURL, p.ExpiresAt); err != nil {
        return fmt.Errorf("send %s email: %w", passwordResetTask.TypeName(), err)
    }
    h.logger.InfoContext(ctx, "email task processed", "type", passwordResetTask.TypeName())
    return nil
}

func (h *EmailHandler) expired(ctx context.Context, p identityout.EmailTask, t asynq_.TaskType) bool {
    if p.ExpiresAt.After(time.Now()) {
        return false
    }
    h.logger.InfoContext(ctx, "skip expired email task", "type", t.TypeName())
    return true
}
