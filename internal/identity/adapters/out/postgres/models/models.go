package models

import (
	"time"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
)

type UserModel struct {
	ID              string    `db:"id"`
	Email           string    `db:"email"`
	FirstName       string    `db:"first_name"`
	LastName        string    `db:"last_name"`
	PhoneNumber     *string   `db:"phone_number"`
	PasswordHash    string    `db:"password_hash"`
	IsEmailVerified bool      `db:"is_email_verified"`
	IsActive        bool      `db:"is_active"`
	AuthVersion     int64     `db:"auth_version"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}

func (m UserModel) ToDomain() (*identitydomain.User, error) {
	phone := ""
	if m.PhoneNumber != nil {
		phone = *m.PhoneNumber
	}
	return identitydomain.ReconstituteUser(
		m.ID,
		m.Email,
		m.FirstName,
		m.LastName,
		phone,
		m.PasswordHash,
		m.IsEmailVerified,
		m.IsActive,
		m.AuthVersion,
		m.CreatedAt,
		m.UpdatedAt,
	)
}

type TenantModel struct {
	ID        string    `db:"id"`
	Name      string    `db:"name"`
	Slug      string    `db:"slug"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (m TenantModel) ToDomain() (*identitydomain.Tenant, error) {
	id, err := parseUUID(m.ID)
	if err != nil {
		return nil, err
	}
	return identitydomain.ReconstituteTenant(
		id, m.Name, m.Slug, m.Status, m.CreatedAt, m.UpdatedAt,
	)
}

type MembershipModel struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	TenantID  string    `db:"tenant_id"`
	Role      string    `db:"role"`
	IsActive  bool      `db:"is_active"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (m MembershipModel) ToDomain() (*identitydomain.Membership, error) {
	tenantID, err := parseUUID(m.TenantID)
	if err != nil {
		return nil, err
	}
	return identitydomain.ReconstituteMembership(
		m.ID, m.UserID, tenantID, m.Role, m.IsActive, m.CreatedAt, m.UpdatedAt,
	)
}

type TokenModel struct {
	ID        string     `db:"id"`
	UserID    string     `db:"user_id"`
	TokenHash string     `db:"token_hash"`
	ExpiresAt time.Time  `db:"expires_at"`
	UsedAt    *time.Time `db:"used_at"`
	CreatedAt time.Time  `db:"created_at"`
}

func (m TokenModel) ToDomain() *identitydomain.OneTimeToken {
	return identitydomain.ReconstituteOneTimeToken(
		m.ID, m.UserID, m.TokenHash, m.ExpiresAt, m.UsedAt, m.CreatedAt,
	)
}
