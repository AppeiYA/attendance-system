package employeeout

import (
	"context"
	"time"

	"github.com/AppeiYA/attendance-system/internal/employee/domain"
)

// InvitationFilter carries the optional predicates for listing invitations.
// A zero-value filter matches all invitations (no filtering applied).
type InvitationFilter struct {
	// Status restricts results to invitations in this status.
	// A zero value ("") means no status filter.
	Status domain.InvitationStatus
}

// EmployeeInvitationRepository persists and retrieves invitation aggregates.
type EmployeeInvitationRepository interface {
	// Save stores a new invitation.
	Save(ctx context.Context, invitation *domain.Invitation) error

	// ExpirePendingByEmail marks expired, unaccepted invitations for an email
	// as expired so they no longer reserve that address.
	ExpirePendingByEmail(ctx context.Context, tenantID, email string, now time.Time) error

	// FindByID returns the invitation with the given ID inside tenantID, or an
	// error if no matching row exists.
	FindByID(ctx context.Context, tenantID, invitationID string) (*domain.Invitation, error)

	// FindByTokenHash returns the invitation whose stored token hash matches
	// tokenHash, or an error if no matching row exists.
	FindByTokenHash(ctx context.Context, tokenHash string) (*domain.Invitation, error)

	// Update persists mutations to an existing invitation.
	Update(ctx context.Context, invitation *domain.Invitation) error

	// UpdateDeliveryStatus applies a worker outcome only while the token hash
	// still identifies the current issuance. It must not overwrite invitation
	// fields changed by a concurrent resend or acceptance.
	UpdateDeliveryStatus(
		ctx context.Context,
		tenantID, invitationID, tokenHash string,
		status domain.InvitationStatus,
		at time.Time,
	) error

	// ListByTenantID returns one page of invitations belonging to tenantID,
	// restricted by filter. limit and offset must already be normalized by the
	// caller. Pair with CountByTenantID to build pagination metadata.
	ListByTenantID(ctx context.Context, tenantID string, filter InvitationFilter, limit, offset int) ([]*domain.Invitation, error)

	// CountByTenantID returns the total number of invitations matching filter
	// inside tenantID. It is used alongside ListByTenantID to build
	// pagination metadata.
	CountByTenantID(ctx context.Context, tenantID string, filter InvitationFilter) (int, error)
}
