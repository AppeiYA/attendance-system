package domain

import (
	"math"
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidUserID               = customerrors.NewInternalServerError("invalid user id")
	ErrInvalidFirstNameAndLastName = customerrors.NewBadRequestError("invalid first name or last name")
	ErrInvalidUserEmail            = customerrors.NewBadRequestError("invalid user email")
	ErrInvalidPhoneNumber          = customerrors.NewBadRequestError("invalid phone number")
	ErrInvalidAuthVersion          = customerrors.NewInternalServerError("invalid authentication version")
	ErrAuthVersionExhausted        = customerrors.NewInternalServerError("authentication version exhausted")
	ErrInactiveUser                = customerrors.NewUnauthorizedError("user is inactive")
)

// User is the global identity aggregate. A user can belong to zero or more
// tenants through memberships; the tenant-specific role lives on the
// membership, not here.
type User struct {
	id              string
	email           *shareddomain.Email
	firstName       *Username
	lastName        *Username
	phoneNumber     *shareddomain.PhoneNumber
	passwordHash    *PasswordHash
	isEmailVerified bool
	isActive        bool
	authVersion     int64
	createdAt       time.Time
	updatedAt       time.Time
}

// NewUser creates an active, unverified user.
func NewUser(
	id string,
	email *shareddomain.Email,
	firstName *Username,
	lastName *Username,
	phoneNumber *shareddomain.PhoneNumber,
	passwordHash *PasswordHash,
) (*User, error) {
	if !validUserID(id) {
		return nil, ErrInvalidUserID
	}
	if email == nil || email.IsZero() {
		return nil, ErrInvalidUserEmail
	}
	if firstName == nil || lastName == nil {
		return nil, ErrInvalidFirstNameAndLastName
	}
	if passwordHash == nil {
		return nil, ErrInvalidPasswordHash
	}
	if phoneNumber != nil && phoneNumber.IsZero() {
		phoneNumber = nil
	}

	now := time.Now().UTC()
	return &User{
		id:           id,
		email:        email,
		firstName:    firstName,
		lastName:     lastName,
		phoneNumber:  phoneNumber,
		passwordHash: passwordHash,
		isActive:     true,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

// ReconstituteUser rebuilds a user from persisted columns. It validates every
// stored value so a corrupted row cannot enter the domain unnoticed.
func ReconstituteUser(
	id string,
	email string,
	firstName string,
	lastName string,
	phoneNumber string,
	passwordHash string,
	isEmailVerified bool,
	isActive bool,
	authVersion int64,
	createdAt time.Time,
	updatedAt time.Time,
) (*User, error) {
	if !validUserID(id) {
		return nil, ErrInvalidUserID
	}
	if authVersion < 0 {
		return nil, ErrInvalidAuthVersion
	}

	emailObject, err := shareddomain.NewEmail(email)
	if err != nil {
		return nil, ErrInvalidUserEmail
	}

	firstNameObject, err := NewUsername(firstName, FirstName)
	if err != nil {
		return nil, ErrInvalidFirstNameAndLastName
	}
	lastNameObject, err := NewUsername(lastName, LastName)
	if err != nil {
		return nil, ErrInvalidFirstNameAndLastName
	}

	phoneObject, err := shareddomain.NewOptionalPhoneNumber(phoneNumber)
	if err != nil {
		return nil, ErrInvalidPhoneNumber
	}

	password, err := NewPasswordHash(passwordHash)
	if err != nil {
		return nil, err
	}

	return &User{
		id:              id,
		email:           emailObject,
		firstName:       firstNameObject,
		lastName:        lastNameObject,
		phoneNumber:     phoneObject,
		passwordHash:    password,
		isEmailVerified: isEmailVerified,
		isActive:        isActive,
		authVersion:     authVersion,
		createdAt:       createdAt.UTC(),
		updatedAt:       updatedAt.UTC(),
	}, nil
}

func validUserID(id string) bool {
	return id != "" && strings.HasPrefix(id, shareddomain.UserIDPrefix+"-")
}

func (u *User) ID() string {
	return u.id
}

func (u *User) Email() *shareddomain.Email {
	return u.email
}

func (u *User) FirstName() *Username {
	return u.firstName
}

func (u *User) LastName() *Username {
	return u.lastName
}

func (u *User) PhoneNumber() *shareddomain.PhoneNumber {
	return u.phoneNumber
}

func (u *User) PasswordHash() *PasswordHash {
	return u.passwordHash
}

func (u *User) IsEmailVerified() bool {
	return u.isEmailVerified
}

func (u *User) IsActive() bool {
	return u.isActive
}

func (u *User) AuthVersion() int64 {
	return u.authVersion
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}

// VerifyEmail marks the address verified. It is idempotent.
func (u *User) VerifyEmail() {
	if u.isEmailVerified {
		return
	}
	u.isEmailVerified = true
	u.touch()
}

// ChangePassword replaces the password hash and advances the auth version so
// credentials issued before the change can be rejected.
func (u *User) ChangePassword(hash *PasswordHash) error {
	if hash == nil {
		return ErrInvalidPasswordHash
	}
	if u.authVersion == math.MaxInt64 {
		return ErrAuthVersionExhausted
	}
	u.passwordHash = hash
	u.authVersion++
	u.touch()
	return nil
}

// UpdateProfile changes the editable profile fields. Empty optional values are
// allowed for the phone number.
func (u *User) UpdateProfile(firstName, lastName string, phoneNumber *shareddomain.PhoneNumber) error {
	first, err := NewUsername(firstName, FirstName)
	if err != nil {
		return err
	}
	last, err := NewUsername(lastName, LastName)
	if err != nil {
		return err
	}
	if phoneNumber != nil && phoneNumber.IsZero() {
		phoneNumber = nil
	}

	u.firstName = first
	u.lastName = last
	u.phoneNumber = phoneNumber
	u.touch()
	return nil
}

// Deactivate disables the account. Deactivated users cannot authenticate or
// refresh, but their data is retained.
func (u *User) Deactivate() {
	if !u.isActive {
		return
	}
	u.isActive = false
	u.touch()
}

// Activate re-enables a deactivated account.
func (u *User) Activate() {
	if u.isActive {
		return
	}
	u.isActive = true
	u.touch()
}

func (u *User) touch() {
	u.updatedAt = time.Now().UTC()
}
