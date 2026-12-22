package worker

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

// EmailEnqueuer adapts the shared asynq queue to the identity email queue port.
type EmailEnqueuer struct {
	queue    *asynq_.AsynqQueue
	frontend config.FrontendConfig
}

var _ identityout.EmailEnqueuer = (*EmailEnqueuer)(nil)

func NewEmailEnqueuer(
	queue *asynq_.AsynqQueue,
	frontend config.FrontendConfig,
) *EmailEnqueuer {
	return &EmailEnqueuer{queue: queue, frontend: frontend}
}

func (e *EmailEnqueuer) Enqueue(
	ctx context.Context,
	emailType identityout.EmailType,
	message identityout.EmailMessage,
) error {
	if e == nil || e.queue == nil {
		return customerrors.NewInternalServerError("email enqueuer is not configured")
	}
	taskType, ok := emailTaskTypes[emailType]
	if !ok {
		return customerrors.NewInternalServerError(fmt.Sprintf("unknown email type: %q", emailType))
	}
	path := e.frontend.VerificationPath
	if emailType == identityout.EmailTypePasswordReset {
		path = e.frontend.PasswordResetPath
	}
	actionURL, err := buildActionURL(e.frontend.BaseURL, path, message.Token)
	if err != nil {
		return err
	}
	task := identityout.EmailTask{
		To:        message.To,
		ActionURL: actionURL,
		ExpiresAt: message.ExpiresAt,
	}
	return e.queue.Enqueue(ctx, taskType, task)
}

func buildActionURL(baseURL, path, token string) (string, error) {
	pathURL, err := url.Parse(path)
	if err != nil || pathURL.IsAbs() || pathURL.Host != "" ||
		pathURL.RawQuery != "" || pathURL.Fragment != "" ||
		!strings.HasPrefix(pathURL.Path, "/") || strings.HasPrefix(pathURL.Path, "//") {
		return "", customerrors.NewInternalServerError("frontend email path must be an absolute path without query or fragment")
	}
	base, err := url.Parse(baseURL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") ||
		base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return "", customerrors.NewInternalServerError("invalid frontend base URL")
	}
	actionURL := base.ResolveReference(pathURL)
	query := actionURL.Query()
	query.Set("token", token)
	actionURL.RawQuery = query.Encode()
	return actionURL.String(), nil
}
