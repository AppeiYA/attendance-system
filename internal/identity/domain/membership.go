package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

type Role string

const (
	RoleOwner   Role = "owner"
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleMember  Role = "member"
)

var (
	ErrInvalidMembershipID   = customerrors.NewInternalServerError("invalid membership id")
	ErrInvalidMembershipRole = customerrors.NewBadRequestError("invalid membership role")
	ErrMembershipInactive    = customerrors.NewForbiddenError("membership is not active")
	ErrNotAMember            = customerrors.NewForbiddenError("user does not belong to this tenant")
)

// Membership links a global user to a tenant and carries the tenant-specific
// role. A user may have one membership per tenant.
type Membership struct {
	id        string
	userID    string
	tenantID  uuid.UUID
	role      Role
	isActive  bool
	createdAt time.Time
	updatedAt time.Time
}

func NewMembership(id, userID string, tenantID uuid.UUID, role Role) (*Membership, error) {
	if id == "" || !strings.HasPrefix(id, shareddomain.MembershipIDPrefix+"-") {
		return nil, ErrInvalidMembershipID
	}
	if userID == "" {
		return nil, ErrInvalidUserID
	}
	if tenantID == uuid.Nil {
		return nil, ErrInvalidTenantID
	}
	if !role.IsValid() {
		return nil, ErrInvalidMembershipRole
	}

	now := time.Now().UTC()
	return &Membership{
		id:        id,
		userID:    userID,
		tenantID:  tenantID,
		role:      role,
		isActive:  true,
		createdAt: now,
		updatedAt: now,
	}, nil
}

func ReconstituteMembership(
	id, userID string,
	tenantID uuid.UUID,
	role string,
	isActive bool,
	createdAt, updatedAt time.Time,
) (*Membership, error) {
	if id == "" {
		return nil, ErrInvalidMembershipID
	}
	if userID == "" {
		return nil, ErrInvalidUserID
	}
	if tenantID == uuid.Nil {
		return nil, ErrInvalidTenantID
	}
	membershipRole := Role(role)
	if !membershipRole.IsValid() {
		return nil, ErrInvalidMembershipRole
	}
	return &Membership{
		id:        id,
		userID:    userID,
		tenantID:  tenantID,
		role:      membershipRole,
		isActive:  isActive,
		createdAt: createdAt.UTC(),
		updatedAt: updatedAt.UTC(),
	}, nil
}

func (m *Membership) ID() string {
	return m.id
}

func (m *Membership) UserID() string {
	return m.userID
}

func (m *Membership) TenantID() uuid.UUID {
	return m.tenantID
}

func (m *Membership) Role() Role {
	return m.role
}

func (m *Membership) IsActive() bool {
	return m.isActive
}

func (m *Membership) CreatedAt() time.Time {
	return m.createdAt
}

func (m *Membership) UpdatedAt() time.Time {
	return m.updatedAt
}

func (m *Membership) ChangeRole(role Role) error {
	if !role.IsValid() {
		return ErrInvalidMembershipRole
	}
	m.role = role
	m.touch()
	return nil
}

func (m *Membership) Deactivate() {
	if !m.isActive {
		return
	}
	m.isActive = false
	m.touch()
}

func (m *Membership) Activate() {
	if m.isActive {
		return
	}
	m.isActive = true
	m.touch()
}

func (m *Membership) touch() {
	m.updatedAt = time.Now().UTC()
}

func (r Role) IsValid() bool {
	switch r {
	case RoleOwner, RoleAdmin, RoleManager, RoleMember:
		return true
	default:
		return false
	}
}

// CanManage reports whether the role may administer tenant resources.
func (r Role) CanManage() bool {
	return r == RoleOwner || r == RoleAdmin
}
