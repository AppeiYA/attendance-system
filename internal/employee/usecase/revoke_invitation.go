package usecase

import (
	"context"
	"time"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
)

type revokeInvitationUsecase struct {
	d *deps
}

var _ employeein.RevokeInvitationUseCase = (*revokeInvitationUsecase)(nil)

func (u *revokeInvitationUsecase) Execute(
	ctx context.Context,
	req employeein.RevokeInvitationRequest,
) error {
	ctx, tenantID, err := tenantContext(ctx, req.TenantID)
	if err != nil {
		return err
	}
	if err := u.d.authorizeInviter(ctx, tenantID, req.InvitedByMembershipID); err != nil {
		return err
	}
	if req.InvitationID == "" {
		return employeeout.ErrInvitationNotFound
	}

	var expired bool
	now := time.Now().UTC()

	err = u.d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		found, err := u.d.Invitations.FindByID(txctx, tenantID, req.InvitationID)
		if err != nil {
			return err
		}

		switch found.Status() {
		case employeedomain.InvitationStatusAccepted:
			return employeedomain.ErrInvitationAlreadyAccepted
		case employeedomain.InvitationStatusRevoked:
			return employeedomain.ErrInvitationRevoked
		case employeedomain.InvitationStatusExpired:
			expired = true
			return nil
		}
		if found.IsExpired(now) {
			if err := found.Expire(now); err != nil {
				return err
			}
			if err := u.d.Invitations.Update(txctx, found); err != nil {
				return err
			}
			expired = true
			return nil
		}

		if err := found.Revoke(now); err != nil {
			return err
		}
		return u.d.Invitations.Update(txctx, found)
	})
	if err != nil {
		return err
	}
	if expired {
		return employeedomain.ErrInvitationExpired
	}
	return nil
}
