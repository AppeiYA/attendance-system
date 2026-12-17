package usecase

import (
	"context"
	"time"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
)

type resendInvitationUsecase struct {
	d *deps
}

var _ employeein.ResendInvitationUseCase = (*resendInvitationUsecase)(nil)

func (u *resendInvitationUsecase) Execute(
	ctx context.Context,
	req employeein.ResendInvitationRequest,
) (*employeein.ResendInvitationResponse, error) {
	ctx, tenantID, err := tenantContext(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	if req.InvitationID == "" {
		return nil, employeeout.ErrInvitationNotFound
	}

	var invitation *employeedomain.Invitation
	var rawToken string
	var expired bool

	now := time.Now().UTC()
	expiresAt := now.Add(u.d.cfg.InvitationTTL)

	err = u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		found, err := u.d.Invitations.FindByID(txctx, tenantID, req.InvitationID)
		if err != nil {
			return err
		}
		invitation = found

		switch invitation.Status() {
		case employeedomain.InvitationStatusAccepted:
			return employeedomain.ErrInvitationAlreadyAccepted
		case employeedomain.InvitationStatusRevoked:
			return employeedomain.ErrInvitationRevoked
		case employeedomain.InvitationStatusExpired:
			expired = true
			return nil
		}
		if invitation.IsExpired(now) {
			if err := invitation.Expire(now); err != nil {
				return err
			}
			if err := u.d.Invitations.Update(txctx, invitation); err != nil {
				return err
			}
			expired = true
			return nil
		}

		rawToken, err = u.d.Tokens.Generate()
		if err != nil {
			return err
		}
		tokenHash, err := employeedomain.NewInvitationTokenHash(u.d.TokenHasher.Hash(rawToken))
		if err != nil {
			return err
		}
		if err := invitation.ReissueToken(tokenHash, expiresAt, now); err != nil {
			return err
		}
		return u.d.Invitations.Update(txctx, invitation)
	})
	if err != nil {
		return nil, err
	}
	if expired {
		return nil, employeedomain.ErrInvitationExpired
	}

	if err := u.d.Sender.SendInvitation(
		ctx,
		invitation.InvitedEmail().Value(),
		rawToken,
		invitation.ExpiresAt(),
	); err != nil {
		u.d.markInvitationFailedBestEffort(ctx, invitation, invitation.ID())
		return nil, err
	}
	if err := u.d.markInvitationDelivered(ctx, invitation); err != nil {
		u.d.Logger.WarnContext(ctx, "mark invitation delivered",
			"invitation_id", invitation.ID(),
			"error.message", err.Error())
		return nil, err
	}

	return &employeein.ResendInvitationResponse{
		InvitationID: invitation.ID(),
		InvitedEmail: invitation.InvitedEmail().Value(),
		ExpiresAt:    invitation.ExpiresAt(),
	}, nil
}
