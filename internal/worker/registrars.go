package worker

import (
	"fmt"
	"log/slog"

	identityemailadapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/email"
	identityadapter "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/worker"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/email/resend"
)

// DefaultRegistrars builds the production task registrars for every domain.
func DefaultRegistrars(cfg *config.Config, logger *slog.Logger) ([]Registrar, error) {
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

	return []Registrar{emailHandler}, nil
}
