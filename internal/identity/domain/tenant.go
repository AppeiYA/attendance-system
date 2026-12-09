package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

type TenantStatus string

const (
	TenantActive    TenantStatus = "active"
	TenantSuspended TenantStatus = "suspended"
	TenantInactive  TenantStatus = "inactive"
)

var (
	ErrInvalidTenantID     = customerrors.NewInternalServerError("invalid tenant id")
	ErrInvalidTenantName   = customerrors.NewBadRequestError("tenant name is required")
	ErrInvalidTenantSlug   = customerrors.NewBadRequestError("tenant slug is invalid")
	ErrInvalidTenantStatus = customerrors.NewInternalServerError("invalid tenant status")
	ErrTenantInactive      = customerrors.NewForbiddenError("tenant is not active")
)

// Tenant is the organization boundary. Its identifier is a UUID because the
// existing tenant-scoped infrastructure (PostgreSQL RLS and Redis caches) uses
// UUID tenant identifiers.
type Tenant struct {
	id        uuid.UUID
	name      string
	slug      string
	status    TenantStatus
	createdAt time.Time
	updatedAt time.Time
}

func NewTenant(id uuid.UUID, name, slug string) (*Tenant, error) {
	if id == uuid.Nil {
		return nil, ErrInvalidTenantID
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 120 {
		return nil, ErrInvalidTenantName
	}
	slug = normalizeSlug(slug)
	if !validSlug(slug) {
		return nil, ErrInvalidTenantSlug
	}

	now := time.Now().UTC()
	return &Tenant{
		id:        id,
		name:      name,
		slug:      slug,
		status:    TenantActive,
		createdAt: now,
		updatedAt: now,
	}, nil
}

func ReconstituteTenant(
	id uuid.UUID,
	name, slug, status string,
	createdAt, updatedAt time.Time,
) (*Tenant, error) {
	if id == uuid.Nil {
		return nil, ErrInvalidTenantID
	}
	if strings.TrimSpace(name) == "" {
		return nil, ErrInvalidTenantName
	}
	if !validSlug(slug) {
		return nil, ErrInvalidTenantSlug
	}
	tenantStatus := TenantStatus(status)
	if !tenantStatus.IsValid() {
		return nil, ErrInvalidTenantStatus
	}
	return &Tenant{
		id:        id,
		name:      name,
		slug:      slug,
		status:    tenantStatus,
		createdAt: createdAt.UTC(),
		updatedAt: updatedAt.UTC(),
	}, nil
}

func (t *Tenant) ID() uuid.UUID {
	return t.id
}

func (t *Tenant) Name() string {
	return t.name
}

func (t *Tenant) Slug() string {
	return t.slug
}

func (t *Tenant) Status() TenantStatus {
	return t.status
}

func (t *Tenant) IsActive() bool {
	return t.status == TenantActive
}

func (t *Tenant) CreatedAt() time.Time {
	return t.createdAt
}

func (t *Tenant) UpdatedAt() time.Time {
	return t.updatedAt
}

func (s TenantStatus) IsValid() bool {
	switch s {
	case TenantActive, TenantSuspended, TenantInactive:
		return true
	default:
		return false
	}
}

func (t *Tenant) Deactivate() {
	t.status = TenantInactive
	t.updatedAt = time.Now().UTC()
}

func (t *Tenant) Suspend() {
	t.status = TenantSuspended
	t.updatedAt = time.Now().UTC()
}

func (t *Tenant) Activate() {
	t.status = TenantActive
	t.updatedAt = time.Now().UTC()
}

func normalizeSlug(slug string) string {
	return strings.ToLower(strings.TrimSpace(slug))
}

func validSlug(slug string) bool {
	if len(slug) < 2 || len(slug) > 63 {
		return false
	}
	if slug[0] == '-' || slug[len(slug)-1] == '-' {
		return false
	}
	for _, r := range slug {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '-':
		default:
			return false
		}
	}
	return true
}
