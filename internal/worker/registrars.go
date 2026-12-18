package worker

import (
	"fmt"
	"log/slog"

	employeeadapter "github.com/AppeiYA/attendance-system/internal/employee/adapters/out/worker"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	identityemailadapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/email"
	identityadapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/worker"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/email/resend"
)

// DefaultRegistrars builds the production task registrars for every domain.
func DefaultRegistrars(
	cfg *config.Config,
	logger *slog.Logger,
	deliveryStatus employeein.InvitationDeliveryStatusUseCase,
) ([]Registrar, error) {
	if cfg == nil {
		return nil, fmt.Errorf("worker: config is required")
	}
	if logger == nil {
		logger = slog.Default()
	}

	var emailSender identityout.EmailSender
	if cfg.Email.Resend != nil {
		resendClient, err := resend.New(cfg.Email.Resend, nil)
		if err != nil {
			return nil, fmt.Errorf("worker: build resend client: %w", err)
		}
		emailSender = identityemailadapter.NewResendSender(resendClient)
	} else {
		emailSender = identityemailadapter.NewNoopSender(logger)
	}

	emailHandler, err := identityadapter.NewEmailHandler(emailSender, logger)
	if err != nil {
		return nil, err
	}

	invitationEmailSender, ok := emailSender.(employeeout.InvitationEmailSender)
	if !ok {
		return nil, fmt.Errorf("worker: email sender does not support employee invitations")
	}
	invitationHandler, err := employeeadapter.NewInvitationHandler(invitationEmailSender, deliveryStatus, logger)
	if err != nil {
		return nil, err
	}

	combined := RegistrarFunc(func(r asynq_.Registry) {
		emailHandler.Register(r)
		invitationHandler.Register(r)
	})
	return []Registrar{combined}, nil
}
