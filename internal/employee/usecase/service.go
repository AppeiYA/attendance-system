// Package usecase implements the employee application services. It depends
// only on the employee domain, its ports and shared/identity domain types: no
// Gin, sqlx, Redis or worker imports are allowed here.
package usecase

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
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
	Hasher       employeeout.PasswordHasher
	Accounts     employeeout.InvitationAccountProvisioner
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
		return nil, errors.New("employee usecase: employee repository is required")
	}
	if dependencies.Invitations == nil {
		return nil, errors.New("employee usecase: invitation repository is required")
	}
	if dependencies.Memberships == nil {
		return nil, errors.New("employee usecase: membership reader is required")
	}
	if dependencies.Identity == nil {
		return nil, errors.New("employee usecase: identity reader is required")
	}
	if dependencies.Tokens == nil {
		return nil, errors.New("employee usecase: invitation token generator is required")
	}
	if dependencies.TokenHasher == nil {
		return nil, errors.New("employee usecase: invitation token hasher is required")
	}
	if dependencies.Sender == nil {
		return nil, errors.New("employee usecase: invitation sender is required")
	}
	if dependencies.IDs == nil {
		return nil, errors.New("employee usecase: id generator is required")
	}
	if dependencies.Transactions == nil {
		return nil, errors.New("employee usecase: transaction manager is required")
	}
	if dependencies.Accounts != nil && dependencies.Hasher == nil {
		return nil, errors.New("employee usecase: password hasher is required when account provisioning is configured")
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

func (d *deps) markInvitationDelivered(ctx context.Context, invitation *employeedomain.Invitation) error {
	if err := invitation.MarkDelivered(); err != nil {
		return err
	}
	return d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		return d.Invitations.Update(txctx, invitation)
	})
}

func (d *deps) markInvitationFailedBestEffort(
	ctx context.Context,
	invitation *employeedomain.Invitation,
	invitationID string,
) {
	if err := invitation.MarkFailed(); err != nil {
		return
	}
	if err := d.Transactions.WithinTransaction(ctx, func(txctx context.Context) error {
		return d.Invitations.Update(txctx, invitation)
	}); err != nil {
		d.Logger.WarnContext(ctx, "mark invitation delivery failed",
			"invitation_id", invitationID,
			"error.message", err.Error())
	}
}
