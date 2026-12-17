package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
)

// InvitationHandler processes queued employee invitation emails.
type InvitationHandler struct {
	logger *slog.Logger
	sender employeeout.InvitationEmailSender
}

func NewInvitationHandler(
	sender employeeout.InvitationEmailSender,
	logger *slog.Logger,
) (*InvitationHandler, error) {
	if sender == nil {
		return nil, fmt.Errorf("invitation handler: sender is required")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &InvitationHandler{logger: logger, sender: sender}, nil
}

func (h *InvitationHandler) Register(r asynq_.Registry) {
	asynq_.Handle(r, employeeInvitationTask, h.handleInvitation)
}

func (h *InvitationHandler) handleInvitation(ctx context.Context, p employeeout.InvitationTask) error {
	if !p.ExpiresAt.After(time.Now()) {
		h.logger.InfoContext(ctx, "skip expired email task", "type", employeeInvitationTask.TypeName())
		return nil
	}
	if err := h.sender.SendInvitationEmail(ctx, p.To, p.ActionURL, p.ExpiresAt); err != nil {
		return fmt.Errorf("send %s email: %w", employeeInvitationTask.TypeName(), err)
	}
	h.logger.InfoContext(ctx, "email task processed", "type", employeeInvitationTask.TypeName())
	return nil
}
