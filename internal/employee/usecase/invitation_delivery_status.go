package usecase

import (
	"context"
	"time"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

type invitationDeliveryStatusUsecase struct {
	invitations  employeeout.EmployeeInvitationRepository
	transactions employeeout.TransactionManager
}

var _ employeein.InvitationDeliveryStatusUseCase = (*invitationDeliveryStatusUsecase)(nil)

func NewInvitationDeliveryStatusUseCase(
	invitations employeeout.EmployeeInvitationRepository,
	transactions employeeout.TransactionManager,
) (employeein.InvitationDeliveryStatusUseCase, error) {
	if invitations == nil {
		return nil, customerrors.NewInternalServerError("employee delivery status: invitation repository is required")
	}
	if transactions == nil {
		return nil, customerrors.NewInternalServerError("employee delivery status: transaction manager is required")
	}
	return &invitationDeliveryStatusUsecase{
		invitations:  invitations,
		transactions: transactions,
	}, nil
}

func (u *invitationDeliveryStatusUsecase) IsCurrentAttempt(
	ctx context.Context,
	tenantID, invitationID, tokenHash string,
) (bool, error) {
	ctx, tenantID, err := tenantContext(ctx, tenantID)
	if err != nil {
		return false, err
	}
	current := false
	err = u.transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		invitation, err := u.invitations.FindByID(txctx, tenantID, invitationID)
		if err != nil {
			return err
		}
		current = invitation.TokenHash().Value() == tokenHash &&
			(invitation.Status() == employeedomain.InvitationStatusPending ||
				invitation.Status() == employeedomain.InvitationStatusFailed)
		return nil
	})
	return current, err
}

func (u *invitationDeliveryStatusUsecase) MarkDelivered(
	ctx context.Context,
	tenantID, invitationID, tokenHash string,
) error {
	return u.update(ctx, tenantID, invitationID, tokenHash, time.Now().UTC(), func(invitation *employeedomain.Invitation, at time.Time) error {
		if err := expireIfNeeded(invitation, at); err != nil {
			return err
		}
		if isTerminalInvitation(invitation.Status()) {
			return nil
		}
		return invitation.MarkDelivered()
	})
}

func (u *invitationDeliveryStatusUsecase) MarkFailed(
	ctx context.Context,
	tenantID, invitationID, tokenHash string,
) error {
	return u.update(ctx, tenantID, invitationID, tokenHash, time.Now().UTC(), func(invitation *employeedomain.Invitation, at time.Time) error {
		if err := expireIfNeeded(invitation, at); err != nil {
			return err
		}
		if isTerminalInvitation(invitation.Status()) {
			return nil
		}
		return invitation.MarkFailed()
	})
}

func (u *invitationDeliveryStatusUsecase) MarkExpired(
	ctx context.Context,
	tenantID, invitationID, tokenHash string,
	at time.Time,
) error {
	if at.IsZero() {
		return employeedomain.ErrInvalidInvitationTimestamp
	}
	return u.update(ctx, tenantID, invitationID, tokenHash, at.UTC(), func(invitation *employeedomain.Invitation, now time.Time) error {
		if isTerminalInvitation(invitation.Status()) {
			return nil
		}
		if invitation.IsExpired(now) {
			return invitation.Expire(now)
		}
		return nil
	})
}

func (u *invitationDeliveryStatusUsecase) update(
	ctx context.Context,
	tenantID, invitationID, tokenHash string,
	now time.Time,
	mutate func(*employeedomain.Invitation, time.Time) error,
) error {
	ctx, tenantID, err := tenantContext(ctx, tenantID)
	if err != nil {
		return err
	}
	return u.transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		invitation, err := u.invitations.FindByID(txctx, tenantID, invitationID)
		if err != nil {
			return err
		}
		if invitation.TokenHash().Value() != tokenHash {
			return nil
		}
		previousStatus := invitation.Status()
		if err := mutate(invitation, now); err != nil {
			return err
		}
		if invitation.Status() == previousStatus {
			return nil
		}
		return u.invitations.UpdateDeliveryStatus(
			txctx,
			tenantID,
			invitationID,
			tokenHash,
			invitation.Status(),
			now,
		)
	})
}

func expireIfNeeded(invitation *employeedomain.Invitation, now time.Time) error {
	if !isTerminalInvitation(invitation.Status()) && invitation.IsExpired(now) {
		return invitation.Expire(now)
	}
	return nil
}

func isTerminalInvitation(status employeedomain.InvitationStatus) bool {
	return status == employeedomain.InvitationStatusAccepted ||
		status == employeedomain.InvitationStatusRevoked ||
		status == employeedomain.InvitationStatusExpired
}
