package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

func TestProvisionUserFromInvitationCreatesVerifiedUserAndMembership(t *testing.T) {
	tenantID := uuid.New()
	users := &provisionUsersRepository{
		getUserByEmail: func(context.Context, string) (*identitydomain.User, error) {
			return nil, identityout.ErrUserNotFound
		},
	}
	tenants := &provisionTenantRepository{
		getMembership: func(context.Context, string, uuid.UUID) (*identitydomain.Membership, error) {
			return nil, identityout.ErrMembershipNotFound
		},
	}
	portIn := mustNewUseCases(t, Config{}, Dependencies{
		Users:        users,
		Tenants:      tenants,
		IDs:          &stubIDGen{id: shareddomain.UserIDPrefix + "-invited"},
		Hasher:       &spyHasher{},
		Transactions: provisionTransactionManager{},
	})

	response, err := portIn.ProvisionUserFromInvitation.Execute(context.Background(), identityin.ProvisionUserFromInvitationRequest{
		MembershipID: shareddomain.MembershipIDPrefix + "-reserved",
		TenantID:     tenantID.String(),
		Email:        "New.Hire@example.com",
		PhoneNumber:  "+14155552671",
		FirstName:    "New",
		LastName:     "Hire",
		Password:     "Str0ng!Passw0rd",
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if response.UserID != shareddomain.UserIDPrefix+"-invited" ||
		response.MembershipID != shareddomain.MembershipIDPrefix+"-reserved" {
		t.Fatalf("response = %+v, want generated user and reserved membership IDs", response)
	}
	if len(users.saved) != 1 || users.saved[0].Email().Value() != "new.hire@example.com" ||
		!users.saved[0].IsEmailVerified() {
		t.Fatalf("saved users = %+v, want one normalized, verified user", users.saved)
	}
	if users.saved[0].PasswordHash().Value() != "hashed:Str0ng!Passw0rd" {
		t.Fatalf("saved password hash = %q, want hashed password", users.saved[0].PasswordHash().Value())
	}
	if len(tenants.savedMemberships) != 1 ||
		tenants.savedMemberships[0].ID() != shareddomain.MembershipIDPrefix+"-reserved" ||
		tenants.savedMemberships[0].Role() != identitydomain.RoleMember {
		t.Fatalf("saved memberships = %+v, want reserved member membership", tenants.savedMemberships)
	}
}

func TestProvisionUserFromInvitationRejectsExistingMembership(t *testing.T) {
	user := makeProvisionTestUser(t, false, true)
	tenantID := uuid.New()
	users := &provisionUsersRepository{
		getUserByEmail: func(context.Context, string) (*identitydomain.User, error) {
			return user, nil
		},
	}
	tenants := &provisionTenantRepository{
		getMembership: func(context.Context, string, uuid.UUID) (*identitydomain.Membership, error) {
			return nil, nil
		},
	}
	portIn := mustNewUseCases(t, Config{}, Dependencies{
		Users:        users,
		Tenants:      tenants,
		IDs:          &stubIDGen{},
		Hasher:       &spyHasher{},
		Transactions: provisionTransactionManager{},
	})

	_, err := portIn.ProvisionUserFromInvitation.Execute(context.Background(), identityin.ProvisionUserFromInvitationRequest{
		MembershipID: shareddomain.MembershipIDPrefix + "-reserved",
		TenantID:     tenantID.String(),
		Email:        user.Email().Value(),
		Password:     "Str0ng!Passw0rd",
	})
	if !errors.Is(err, identityout.ErrMembershipAlreadyExists) {
		t.Fatalf("Execute error = %v, want %v", err, identityout.ErrMembershipAlreadyExists)
	}
	if user.IsEmailVerified() {
		t.Fatal("duplicate membership path must not update existing user")
	}
	if len(tenants.savedMemberships) != 0 {
		t.Fatalf("saved memberships = %d, want 0", len(tenants.savedMemberships))
	}
}

func TestProvisionUserFromInvitationVerifiesExistingUserAndCreatesMembership(t *testing.T) {
	user := makeProvisionTestUser(t, false, true)
	tenantID := uuid.New()
	users := &provisionUsersRepository{
		getUserByEmail: func(context.Context, string) (*identitydomain.User, error) {
			return user, nil
		},
	}
	tenants := &provisionTenantRepository{
		getMembership: func(context.Context, string, uuid.UUID) (*identitydomain.Membership, error) {
			return nil, identityout.ErrMembershipNotFound
		},
	}
	portIn := mustNewUseCases(t, Config{}, Dependencies{
		Users:        users,
		Tenants:      tenants,
		IDs:          &stubIDGen{},
		Hasher:       &spyHasher{},
		Transactions: provisionTransactionManager{},
	})

	response, err := portIn.ProvisionUserFromInvitation.Execute(context.Background(), identityin.ProvisionUserFromInvitationRequest{
		MembershipID: shareddomain.MembershipIDPrefix + "-reserved",
		TenantID:     tenantID.String(),
		Email:        user.Email().Value(),
		Password:     "Str0ng!Passw0rd",
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if response.UserID != user.ID() || len(users.updated) != 1 || !user.IsEmailVerified() {
		t.Fatalf("response=%+v, updated users=%d, verified=%t; want existing verified user",
			response, len(users.updated), user.IsEmailVerified())
	}
	if len(users.saved) != 0 || len(tenants.savedMemberships) != 1 {
		t.Fatalf("saved users=%d, memberships=%d; want 0, 1", len(users.saved), len(tenants.savedMemberships))
	}
}

func TestProvisionUserFromInvitationRejectsInactiveExistingUser(t *testing.T) {
	user := makeProvisionTestUser(t, true, false)
	users := &provisionUsersRepository{
		getUserByEmail: func(context.Context, string) (*identitydomain.User, error) {
			return user, nil
		},
	}
	portIn := mustNewUseCases(t, Config{}, Dependencies{
		Users:        users,
		Tenants:      &provisionTenantRepository{},
		IDs:          &stubIDGen{},
		Hasher:       &spyHasher{},
		Transactions: provisionTransactionManager{},
	})

	_, err := portIn.ProvisionUserFromInvitation.Execute(context.Background(), identityin.ProvisionUserFromInvitationRequest{
		MembershipID: shareddomain.MembershipIDPrefix + "-reserved",
		TenantID:     uuid.NewString(),
		Email:        user.Email().Value(),
		Password:     "Str0ng!Passw0rd",
	})
	if !errors.Is(err, identityout.ErrInactiveAccount) {
		t.Fatalf("Execute error = %v, want %v", err, identityout.ErrInactiveAccount)
	}
}

func makeProvisionTestUser(t *testing.T, verified, active bool) *identitydomain.User {
	t.Helper()
	now := time.Now().UTC()
	user, err := identitydomain.ReconstituteUser(
		shareddomain.UserIDPrefix+"-existing",
		"existing@example.com",
		"Existing",
		"User",
		"",
		"stored-password-hash",
		verified,
		active,
		0,
		now,
		now,
	)
	if err != nil {
		t.Fatalf("ReconstituteUser: %v", err)
	}
	return user
}

type provisionUsersRepository struct {
	identityout.UsersRepository
	getUserByEmail func(context.Context, string) (*identitydomain.User, error)
	saved          []*identitydomain.User
	updated        []*identitydomain.User
}

func (r *provisionUsersRepository) GetUserByEmail(ctx context.Context, email string) (*identitydomain.User, error) {
	return r.getUserByEmail(ctx, email)
}

func (r *provisionUsersRepository) SaveUser(_ context.Context, user *identitydomain.User) error {
	r.saved = append(r.saved, user)
	return nil
}

func (r *provisionUsersRepository) UpdateUser(_ context.Context, user *identitydomain.User) error {
	r.updated = append(r.updated, user)
	return nil
}

type provisionTenantRepository struct {
	identityout.TenantRepository
	getMembership    func(context.Context, string, uuid.UUID) (*identitydomain.Membership, error)
	savedMemberships []*identitydomain.Membership
}

func (r *provisionTenantRepository) GetMembership(
	ctx context.Context,
	userID string,
	tenantID uuid.UUID,
) (*identitydomain.Membership, error) {
	return r.getMembership(ctx, userID, tenantID)
}

func (r *provisionTenantRepository) SaveMembership(_ context.Context, membership *identitydomain.Membership) error {
	r.savedMemberships = append(r.savedMemberships, membership)
	return nil
}

type provisionTransactionManager struct{}

func (provisionTransactionManager) WithinGlobalTransaction(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	return fn(ctx)
}

var _ identityout.TransactionManager = provisionTransactionManager{}
