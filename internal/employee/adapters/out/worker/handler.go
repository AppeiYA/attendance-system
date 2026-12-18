package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"

	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

// InvitationHandler processes queued employee invitation emails.
type InvitationHandler struct {
	logger *slog.Logger
	sender employeeout.InvitationEmailSender
	status employeein.InvitationDeliveryStatusUseCase
}

func NewInvitationHandler(
	sender employeeout.InvitationEmailSender,
	status employeein.InvitationDeliveryStatusUseCase,
	logger *slog.Logger,
) (*InvitationHandler, error) {
	if sender == nil {
		return nil, customerrors.NewInternalServerError("invitation handler: sender is required")
	}
	if status == nil {
		return nil, customerrors.NewInternalServerError("invitation handler: delivery status use case is required")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &InvitationHandler{logger: logger, sender: sender, status: status}, nil
}

func (h *InvitationHandler) Register(r asynq_.Registry) {
	asynq_.Handle(r, employeeInvitationTask, h.handleInvitation)
}

func (h *InvitationHandler) handleInvitation(ctx context.Context, p employeeout.InvitationTask) error {
	now := time.Now().UTC()
	if !p.ExpiresAt.After(now) {
		if err := h.status.MarkExpired(ctx, p.TenantID, p.InvitationID, p.TokenHash, now); err != nil {
			return customerrors.WrapInternalServerError(
				fmt.Sprintf("mark %s expired", employeeInvitationTask.TypeName()),
				err,
			)
		}
		h.logger.InfoContext(ctx, "skip expired email task", "type", employeeInvitationTask.TypeName())
		return nil
	}
	current, err := h.status.IsCurrentAttempt(ctx, p.TenantID, p.InvitationID, p.TokenHash)
	if err != nil {
		return customerrors.WrapInternalServerError(
			fmt.Sprintf("check %s attempt", employeeInvitationTask.TypeName()),
			err,
		)
	}
	if !current {
		h.logger.InfoContext(ctx, "skip superseded email task", "type", employeeInvitationTask.TypeName())
		return nil
	}
	if err := h.sender.SendInvitationEmail(ctx, p.To, p.ActionURL, p.ExpiresAt); err != nil {
		sendErr := customerrors.WrapInternalServerError(
			fmt.Sprintf("send %s email", employeeInvitationTask.TypeName()),
			err,
		)
		finalAttempt, retryErr := isFinalInvitationAttempt(ctx)
		if retryErr != nil {
			return customerrors.WrapInternalServerError(
				fmt.Sprintf("determine %s retry state", employeeInvitationTask.TypeName()),
				errors.Join(sendErr, retryErr),
			)
		}
		if !finalAttempt {
			return sendErr
		}
		if statusErr := h.status.MarkFailed(ctx, p.TenantID, p.InvitationID, p.TokenHash); statusErr != nil {
			return customerrors.WrapInternalServerError(
				fmt.Sprintf("mark %s failed", employeeInvitationTask.TypeName()),
				errors.Join(sendErr, statusErr),
			)
		}
		return sendErr
	}
	if err := h.status.MarkDelivered(ctx, p.TenantID, p.InvitationID, p.TokenHash); err != nil {
		return customerrors.WrapInternalServerError(
			fmt.Sprintf("mark %s delivered", employeeInvitationTask.TypeName()),
			err,
		)
	}
	h.logger.InfoContext(ctx, "email task processed", "type", employeeInvitationTask.TypeName())
	return nil
}

func isFinalInvitationAttempt(ctx context.Context) (bool, error) {
	retryCount, ok := asynq.GetRetryCount(ctx)
	if !ok {
		return false, customerrors.NewInternalServerError("retry count is not available in task context")
	}
	maxRetry, ok := asynq.GetMaxRetry(ctx)
	if !ok {
		return false, customerrors.NewInternalServerError("maximum retry count is not available in task context")
	}
	return retryCount >= maxRetry, nil
}
