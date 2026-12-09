package identityout

import (
	"context"

	"github.com/AppeiYA/attendance-system/internal/identity/domain"
	"github.com/google/uuid"
)

// MembershipWithTenant is the join needed to present a user's tenants.
type MembershipWithTenant struct {
	Membership *domain.Membership
	Tenant     *domain.Tenant
}

// TenantRepository persists tenants and memberships.
type TenantRepository interface {
	SaveTenant(ctx context.Context, tenant *domain.Tenant) error
	GetTenantByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error)
	GetTenantBySlug(ctx context.Context, slug string) (*domain.Tenant, error)

	SaveMembership(ctx context.Context, membership *domain.Membership) error
	GetMembership(ctx context.Context, userID string, tenantID uuid.UUID) (*domain.Membership, error)
	ListMembershipsForUser(ctx context.Context, userID string) ([]MembershipWithTenant, error)
}