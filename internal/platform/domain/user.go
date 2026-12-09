// Package domain holds the platform identity aggregate.
package domain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidPlatformUserID       = customerrors.NewInternalServerError("invalid platform user id")
	ErrInvalidPlatformUserEmail    = customerrors.NewBadRequestError("invalid platform user email")
	ErrInvalidPlatformUserName     = customerrors.NewBadRequestError("platform user name is required")
	ErrInvalidPlatformPasswordHash = customerrors.NewInternalServerError("invalid platform password hash")
)

// PlatformUser is an operator of the platform itself. Platform users are
// provisioned out of band and never belong to a tenant.
type PlatformUser struct {
	id           string
	email        *shareddomain.Email
	name         string
	passwordHash string
	isActive     bool
	createdAt    time.Time
	updatedAt    time.Time
}

func NewPlatformUser(
	id string,
	email *shareddomain.Email,
	name string,
	passwordHash string,
) (*PlatformUser, error) {
	name = strings.TrimSpace(name)
	if !validPlatformUserID(id) {
		return nil, ErrInvalidPlatformUserID
	}
	if email == nil || email.IsZero() {
		return nil, ErrInvalidPlatformUserEmail
	}
	if name == "" {
		return nil, ErrInvalidPlatformUserName
	}
	if passwordHash == "" {
		return nil, ErrInvalidPlatformPasswordHash
	}

	now := time.Now().UTC()
	return &PlatformUser{
		id:           id,
		email:        email,
		name:         name,
		passwordHash: passwordHash,
		isActive:     true,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

func ReconstitutePlatformUser(
	id, email, name, passwordHash string,
	isActive bool,
	createdAt, updatedAt time.Time,
) (*PlatformUser, error) {
	if !validPlatformUserID(id) {
		return nil, ErrInvalidPlatformUserID
	}
	emailObject, err := shareddomain.NewEmail(email)
	if err != nil {
		return nil, ErrInvalidPlatformUserEmail
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidPlatformUserName
	}
	if passwordHash == "" {
		return nil, ErrInvalidPlatformPasswordHash
	}

	return &PlatformUser{
		id:           id,
		email:        emailObject,
		name:         name,
		passwordHash: passwordHash,
		isActive:     isActive,
		createdAt:    createdAt.UTC(),
		updatedAt:    updatedAt.UTC(),
	}, nil
}

func validPlatformUserID(id string) bool {
	return id != "" && strings.HasPrefix(id, shareddomain.PlatformUserIDPrefix+"-")
}

func (u *PlatformUser) ID() string                 { return u.id }
func (u *PlatformUser) Email() *shareddomain.Email { return u.email }
func (u *PlatformUser) Name() string               { return u.name }
func (u *PlatformUser) PasswordHash() string       { return u.passwordHash }
func (u *PlatformUser) IsActive() bool             { return u.isActive }
func (u *PlatformUser) CreatedAt() time.Time       { return u.createdAt }
func (u *PlatformUser) UpdatedAt() time.Time       { return u.updatedAt }

func (u *PlatformUser) SetPasswordHash(hash string) error {
	if hash == "" {
		return ErrInvalidPlatformPasswordHash
	}
	u.passwordHash = hash
	u.touch()
	return nil
}

func (u *PlatformUser) UpdateName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrInvalidPlatformUserName
	}
	u.name = name
	u.touch()
	return nil
}

func (u *PlatformUser) Activate() {
	if u.isActive {
		return
	}
	u.isActive = true
	u.touch()
}

func (u *PlatformUser) Deactivate() {
	if !u.isActive {
		return
	}
	u.isActive = false
	u.touch()
}

func (u *PlatformUser) touch() {
	u.updatedAt = time.Now().UTC()
}
