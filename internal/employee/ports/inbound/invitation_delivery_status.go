package employeein

import (
	"context"
	"time"
)

// InvitationDeliveryStatusUseCase reports email delivery outcomes from the
// background worker. tokenHash identifies a specific invitation issuance.
type InvitationDeliveryStatusUseCase interface {
	IsCurrentAttempt(ctx context.Context, tenantID, invitationID, tokenHash string) (bool, error)
	MarkDelivered(ctx context.Context, tenantID, invitationID, tokenHash string) error
	MarkFailed(ctx context.Context, tenantID, invitationID, tokenHash string) error
	MarkExpired(ctx context.Context, tenantID, invitationID, tokenHash string, at time.Time) error
}
