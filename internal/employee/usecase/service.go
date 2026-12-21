// Package usecase implements the employee application services. It depends
// only on the employee domain, its ports and shared/identity domain types: no
// Gin, sqlx, Redis or worker imports are allowed here.
package usecase

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
)

// DefaultInvitationTTL is used when Config.InvitationTTL is not supplied.
const DefaultInvitationTTL = 72 * time.Hour

// Config carries the employee timings the use cases need. It is a plain value
// struct so the application layer never depends on the config package.
type Config struct {
	InvitationTTL time.Duration
}

// Dependencies groups the outbound ports the employee use cases require.
type Dependencies struct {
	Employees    employeeout.EmployeeRepository
	Invitations  employeeout.EmployeeInvitationRepository
	Memberships  employeeout.MembershipReader
	Identity     employeeout.IdentityReader
	Tokens       employeeout.InvitationTokenGenerator
	TokenHasher  employeeout.InvitationTokenHasher
	Sender       employeeout.InvitationSender
	IDs          employeeout.IDGenerator
	Transactions employeeout.TransactionManager
	Accounts     employeeout.InvitationAccountProvisioner // Required to accept invitations.
	Logger       *slog.Logger
}

type deps struct {
	cfg Config
	Dependencies
}

func newDeps(cfg Config, dependencies Dependencies) (*deps, error) {
	if cfg.InvitationTTL <= 0 {
		cfg.InvitationTTL = DefaultInvitationTTL
	}
	if dependencies.Employees == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: employee repository is required")
	}
	if dependencies.Invitations == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: invitation repository is required")
	}
	if dependencies.Memberships == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: membership reader is required")
	}
	if dependencies.Identity == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: identity reader is required")
	}
	if dependencies.Tokens == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: invitation token generator is required")
	}
	if dependencies.TokenHasher == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: invitation token hasher is required")
	}
	if _, err := employeedomain.NewInvitationTokenHash(dependencies.TokenHasher.Hash("")); err != nil {
		return nil, customerrors.NewInternalServerError("employee usecase: invitation token hasher must return a 64-character lowercase hexadecimal hash")
	}
	if dependencies.Sender == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: invitation sender is required")
	}
	if dependencies.IDs == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: id generator is required")
	}
	if dependencies.Transactions == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: transaction manager is required")
	}
	if dependencies.Accounts == nil {
		return nil, customerrors.NewInternalServerError("employee usecase: invitation account provisioner is required")
	}
	d := &deps{cfg: cfg, Dependencies: dependencies}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return d, nil
}

// New builds every employee use case behind the PortIn surface.
func New(cfg Config, dependencies Dependencies) (*employeein.InvitationPortIn, error) {
	d, err := newDeps(cfg, dependencies)
	if err != nil {
		return nil, err
	}

	return &employeein.InvitationPortIn{
		InviteEmployee:   &inviteEmployeeUsecase{d: d},
		AcceptInvitation: &acceptInvitationUsecase{d: d},
		ResendInvitation: &resendInvitationUsecase{d: d},
		RevokeInvitation: &revokeInvitationUsecase{d: d},
	}, nil
}

// tenantContext validates the tenant supplied by the handler and ensures the
// tenant-scoped transaction manager receives a tenant in the context. When the
// request already carries a tenant, the two must agree.
func tenantContext(ctx context.Context, tenantID string) (context.Context, string, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return ctx, "", employeeout.ErrTenantContextRequired
	}
	if current, ok := tenantctx.FromContext(ctx); ok {
		if current.String() != tenantID {
			return ctx, "", employeeout.ErrTenantMismatch
		}
		return ctx, tenantID, nil
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		ctx = tenantctx.WithTenant(ctx, parsed)
	}
	return ctx, tenantID, nil
}

func (d *deps) markInvitationFailedBestEffort(
	ctx context.Context,
	invitation *employeedomain.Invitation,
	invitationID string,
) {
	now := time.Now().UTC()
	var err error
	if invitation.IsExpired(now) {
		err = invitation.Expire(now)
	} else {
		err = invitation.MarkFailed()
	}
	if err != nil {
		return
	}
	if err := d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		return d.Invitations.UpdateDeliveryStatus(
			txctx,
			invitation.TenantID(),
			invitation.ID(),
			invitation.TokenHash().Value(),
			invitation.Status(),
			now,
		)
	}); err != nil {
		d.Logger.WarnContext(ctx, "mark invitation delivery failed",
			"invitation_id", invitationID,
			"error.message", err.Error())
	}
}
