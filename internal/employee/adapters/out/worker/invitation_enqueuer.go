package worker

import (
	"context"
	"net/url"
	"strings"
	"time"

	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

// InvitationEnqueuer adapts the shared asynq queue to the employee invitation
// sender port. It only queues the email; the worker performs delivery.
type InvitationEnqueuer struct {
	queue    *asynq_.AsynqQueue
	frontend config.FrontendConfig
}

var _ employeeout.InvitationSender = (*InvitationEnqueuer)(nil)

func NewInvitationEnqueuer(
	queue *asynq_.AsynqQueue,
	frontend config.FrontendConfig,
) *InvitationEnqueuer {
	return &InvitationEnqueuer{queue: queue, frontend: frontend}
}

func (e *InvitationEnqueuer) SendInvitation(
	ctx context.Context,
	invitationID,
	tenantID,
	to,
	token,
	tokenHash string,
	expiresAt time.Time,
) error {
	if e == nil || e.queue == nil {
		return customerrors.NewInternalServerError("invitation enqueuer is not configured")
	}
	actionURL, err := buildInvitationActionURL(e.frontend.BaseURL, e.frontend.InvitationPath, token)
	if err != nil {
		return err
	}
	task := employeeout.InvitationTask{
		InvitationID: invitationID,
		TenantID:     tenantID,
		TokenHash:    tokenHash,
		To:           to,
		ActionURL:    actionURL,
		ExpiresAt:    expiresAt,
	}
	return e.queue.Enqueue(ctx, employeeInvitationTask, task)
}

func buildInvitationActionURL(baseURL, path, token string) (string, error) {
	if strings.TrimSpace(path) == "" {
		path = "/accept-invitation"
	}
	pathURL, err := url.Parse(path)
	if err != nil || pathURL.IsAbs() || pathURL.Host != "" ||
		pathURL.RawQuery != "" || pathURL.Fragment != "" ||
		!strings.HasPrefix(pathURL.Path, "/") || strings.HasPrefix(pathURL.Path, "//") {
		return "", customerrors.NewInternalServerError("frontend invitation path must be an absolute path without query or fragment")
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
