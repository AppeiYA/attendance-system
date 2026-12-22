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
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/hasher"
)

type stubUsersRepo struct {
	identityout.UsersRepository
	getByEmail func(ctx context.Context, email string) (*identitydomain.User, error)
}

func (r *stubUsersRepo) GetUserByEmail(ctx context.Context, email string) (*identitydomain.User, error) {
	return r.getByEmail(ctx, email)
}

type stubTenantRepo struct {
	identityout.TenantRepository
	listMemberships func(ctx context.Context, userID string) ([]identityout.MembershipWithTenant, error)
}

func (r *stubTenantRepo) ListMembershipsForUser(ctx context.Context, userID string) ([]identityout.MembershipWithTenant, error) {
	return r.listMemberships(ctx, userID)
}

type stubSessionsRepo struct {
	identityout.RefreshSessionRepository
	createFn func(ctx context.Context, session identityout.CreateRefreshSession) error
	listFn   func(ctx context.Context, userID string) ([]identityout.RefreshSessionInfo, error)
	created  []identityout.CreateRefreshSession
	revoked  []string
	events   *[]string
}

func (r *stubSessionsRepo) List(
	ctx context.Context,
	userID string,
) ([]identityout.RefreshSessionInfo, error) {
	if r.listFn == nil {
		return nil, nil
	}
	return r.listFn(ctx, userID)
}

func (r *stubSessionsRepo) Create(
	ctx context.Context,
	session identityout.CreateRefreshSession,
) (*identityout.CreateResult, error) {
	if r.events != nil {
		*r.events = append(*r.events, "sessions.create")
	}
	if r.createFn != nil {
		if err := r.createFn(ctx, session); err != nil {
			return nil, err
		}
	}
	r.created = append(r.created, session)
	return &identityout.CreateResult{}, nil
}

func (r *stubSessionsRepo) Revoke(_ context.Context, tokenHash string) error {
	if r.events != nil {
		*r.events = append(*r.events, "sessions.revoke")
	}
	r.revoked = append(r.revoked, tokenHash)
	return nil
}

type stubTokenService struct {
	identityout.AccessTokenService
	generateFn func(ctx context.Context, claims identityout.AccessTokenClaims) (*identityout.AccessToken, error)
	claims     []identityout.AccessTokenClaims
	events     *[]string
}

func (s *stubTokenService) GenerateUserToken(
	ctx context.Context,
	claims identityout.AccessTokenClaims,
) (*identityout.AccessToken, error) {
	if s.events != nil {
		*s.events = append(*s.events, "tokens.generate")
	}
	s.claims = append(s.claims, claims)
	if s.generateFn != nil {
		return s.generateFn(ctx, claims)
	}
	return &identityout.AccessToken{
		Value:     "access-jwt-token",
		ExpiresIn: 900,
	}, nil
}

type stubOpaqueTokens struct {
	token string
	err   error
}

func (g *stubOpaqueTokens) Generate() (string, error) {
	if g.err != nil {
		return "", g.err
	}
	if g.token != "" {
		return g.token, nil
	}
	return "raw-refresh-token", nil
}

func (g *stubOpaqueTokens) Hash(token string) string {
	return "hash:" + token
}

type stubIDGen struct {
	id  string
	err error
}

func (g *stubIDGen) GenerateID(prefix string) (string, error) {
	if g.err != nil {
		return "", g.err
	}
	if g.id != "" {
		return g.id, nil
	}
	return prefix + "-test-123", nil
}

type spyHasher struct {
	hashResult   string
	emptyHash    bool
	hashErr      error
	compareErr   error
	compareCalls []compareCall
}

type compareCall struct {
	hashedPassword string
	password       string
}

func (h *spyHasher) HashPassword(password string) (string, error) {
	if h.hashErr != nil {
		return "", h.hashErr
	}
	if h.emptyHash {
		return "", nil
	}
	if h.hashResult != "" {
		return h.hashResult, nil
	}
	return "hashed:" + password, nil
}

func mustNewUseCases(t *testing.T, cfg Config, dependencies Dependencies) *identityin.PortIn {
	t.Helper()
	portIn, err := New(cfg, dependencies)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return portIn
}

func (h *spyHasher) ComparePassword(hashedPassword, password string) error {
	h.compareCalls = append(h.compareCalls, compareCall{
		hashedPassword: hashedPassword,
		password:       password,
	})
	return h.compareErr
}

func makeTestUser(t *testing.T, verified, active bool) *identitydomain.User {
	t.Helper()
	now := time.Now().UTC()
	user, err := identitydomain.ReconstituteUser(
		shareddomain.UserIDPrefix+"-1",
		"user@example.com",
		"Grace",
		"Hopper",
		"",
		"$2a$04$storedpasswordhashvalue",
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

func makeMembershipWithTenant(
	t *testing.T,
	userID string,
	tenantID uuid.UUID,
	tenantName string,
	role identitydomain.Role,
	membershipActive bool,
	tenantStatus identitydomain.TenantStatus,
) identityout.MembershipWithTenant {
	t.Helper()
	now := time.Now().UTC()
	slug := "tenant-" + tenantID.String()[:8]
	tenant, err := identitydomain.ReconstituteTenant(
		tenantID,
		tenantName,
		slug,
		string(tenantStatus),
		now,
		now,
	)
	if err != nil {
		t.Fatalf("ReconstituteTenant: %v", err)
	}
	membership, err := identitydomain.ReconstituteMembership(
		shareddomain.MembershipIDPrefix+"-"+tenantID.String()[:8],
		userID,
		tenantID,
		string(role),
		membershipActive,
		now,
		now,
	)
	if err != nil {
		t.Fatalf("ReconstituteMembership: %v", err)
	}
	return identityout.MembershipWithTenant{
		Membership: membership,
		Tenant:     tenant,
	}
}

func TestLogin_InvalidEmail(t *testing.T) {
	repoCalled := false
	h := &spyHasher{hashResult: "$2a$10$dummy"}
	portIn := mustNewUseCases(t, Config{}, Dependencies{
		Users: &stubUsersRepo{
			getByEmail: func(context.Context, string) (*identitydomain.User, error) {
				repoCalled = true
				return nil, identityout.ErrUserNotFound
			},
		},
		Hasher: h,
	})

	resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
		Email:    "not-an-email",
		Password: "some-password",
	})
	if !errors.Is(err, identityout.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
	if resp != nil {
		t.Fatalf("expected nil response, got %+v", resp)
	}
	if repoCalled {
		t.Fatal("expected GetUserByEmail not to be called for invalid email")
	}
	if len(h.compareCalls) != 0 {
		t.Fatalf("expected 0 ComparePassword calls, got %d", len(h.compareCalls))
	}
}

func TestLogin_UnknownEmailPerformsDummyPasswordComparison(t *testing.T) {
	t.Run("compares against dummy hash and returns invalid credentials", func(t *testing.T) {
		h := &spyHasher{
			hashResult: "$2a$10$dummyhashvalueforunknownemailtiming",
			compareErr: errors.New("mismatch"),
		}
		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return nil, identityout.ErrUserNotFound
				},
			},
			Hasher: h,
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "unknown@example.com",
			Password: "some-password",
		})
		if !errors.Is(err, identityout.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
		if resp != nil {
			t.Fatalf("expected nil response, got %+v", resp)
		}
		if len(h.compareCalls) != 1 {
			t.Fatalf("expected 1 ComparePassword call, got %d", len(h.compareCalls))
		}
		got := h.compareCalls[0]
		if got.hashedPassword != h.hashResult {
			t.Fatalf("expected dummy hash %q, got %q", h.hashResult, got.hashedPassword)
		}
		if got.password != "some-password" {
			t.Fatalf("expected password %q, got %q", "some-password", got.password)
		}
	})

	t.Run("returns invalid credentials even if dummy hash comparison returns nil", func(t *testing.T) {
		h := &spyHasher{
			hashResult: "$2a$10$dummyhashvalueforunknownemailtiming",
			compareErr: nil,
		}
		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return nil, identityout.ErrUserNotFound
				},
			},
			Hasher: h,
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "unknown@example.com",
			Password: "timing-equalisation-placeholder",
		})
		if !errors.Is(err, identityout.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
		if resp != nil {
			t.Fatalf("expected nil response, got %+v", resp)
		}
		if len(h.compareCalls) != 1 {
			t.Fatalf("expected 1 ComparePassword call, got %d", len(h.compareCalls))
		}
	})

	t.Run("real bcrypt hasher runs valid dummy comparison for unknown email", func(t *testing.T) {
		realHasher := hasher.NewPasswordHasherWithCost(4)
		d, err := newDeps(Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return nil, identityout.ErrUserNotFound
				},
			},
			Hasher: realHasher,
		})
		if err != nil {
			t.Fatalf("newDeps: %v", err)
		}
		if d.dummyPasswordHash == "" {
			t.Fatal("expected dummyPasswordHash to be initialized")
		}
		if err := realHasher.ComparePassword(d.dummyPasswordHash, "wrong-password"); !errors.Is(err, hasher.ErrPasswordMismatch) {
			t.Fatalf("expected valid bcrypt mismatch for dummy hash, got %v", err)
		}
		uc := &loginUsecase{d: d}
		_, err = uc.Execute(context.Background(), identityin.LoginRequest{
			Email:    "unknown@example.com",
			Password: "timing-equalisation-placeholder",
		})
		if !errors.Is(err, identityout.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("does not compare password on repository error", func(t *testing.T) {
		dbErr := errors.New("database unavailable")
		h := &spyHasher{hashResult: "$2a$10$dummy"}
		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return nil, dbErr
				},
			},
			Hasher: h,
		})

		_, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "some-password",
		})
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
		if len(h.compareCalls) != 0 {
			t.Fatalf("expected 0 ComparePassword calls, got %d", len(h.compareCalls))
		}
	})
}

func TestLogin_AccountAndPasswordChecks(t *testing.T) {
	t.Run("wrong password returns invalid credentials", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		tenantsCalled := false
		h := &spyHasher{compareErr: hasher.ErrPasswordMismatch}
		sessions := &stubSessionsRepo{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					tenantsCalled = true
					return nil, nil
				},
			},
			Sessions: sessions,
			Hasher:   h,
		})

		_, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "wrong-password",
		})
		if !errors.Is(err, identityout.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
		if tenantsCalled {
			t.Fatal("expected ListMembershipsForUser not to be called")
		}
		if len(sessions.created) != 0 {
			t.Fatalf("expected 0 created sessions, got %d", len(sessions.created))
		}
	})

	t.Run("inactive user returns invalid credentials", func(t *testing.T) {
		user := makeTestUser(t, true, false)
		h := &spyHasher{}
		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Hasher: h,
		})

		_, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct-password",
		})
		if !errors.Is(err, identityout.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("unverified email returns invalid credentials", func(t *testing.T) {
		user := makeTestUser(t, false, true)
		h := &spyHasher{}
		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Hasher: h,
		})

		_, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct-password",
		})
		if !errors.Is(err, identityout.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})
}

func TestLogin_TenantSelectionAndWrongTenant(t *testing.T) {
	tenantA := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	tenantB := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	otherTenant := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	t.Run("single active membership issues tenant-scoped tokens", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		sessions := &stubSessionsRepo{}
		tokens := &stubTokenService{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "Alpha", identitydomain.RoleOwner, true, identitydomain.TenantActive),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{token: "refresh-1"},
			IDs:          &stubIDGen{id: "ses-1"},
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:     "user@example.com",
			Password:  "correct",
			IP:        "127.0.0.1",
			UserAgent: "test-agent",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.TenantSelectionRequired {
			t.Fatal("expected TenantSelectionRequired to be false")
		}
		if len(resp.Tenants) != 0 {
			t.Fatalf("expected no tenant list, got %+v", resp.Tenants)
		}
		if resp.Tokens.TenantID != tenantA.String() || resp.Tokens.Role != "owner" {
			t.Fatalf("unexpected token scope: %+v", resp.Tokens)
		}
		if len(tokens.claims) != 1 || tokens.claims[0].TenantID != tenantA || tokens.claims[0].Role != "owner" {
			t.Fatalf("unexpected token claims: %+v", tokens.claims)
		}
		if len(sessions.created) != 1 || sessions.created[0].TenantID != tenantA {
			t.Fatalf("unexpected created sessions: %+v", sessions.created)
		}
	})

	t.Run("multiple active memberships require tenant selection when tenant_id is omitted", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		sessions := &stubSessionsRepo{}
		tokens := &stubTokenService{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "Alpha", identitydomain.RoleOwner, true, identitydomain.TenantActive),
						makeMembershipWithTenant(t, user.ID(), tenantB, "Beta", identitydomain.RoleMember, true, identitydomain.TenantActive),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{},
			IDs:          &stubIDGen{},
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !resp.TenantSelectionRequired {
			t.Fatal("expected TenantSelectionRequired to be true")
		}
		if len(resp.Tenants) != 2 {
			t.Fatalf("expected 2 tenants, got %d", len(resp.Tenants))
		}
		if resp.Tokens.TenantID != "" || resp.Tokens.Role != "" {
			t.Fatalf("expected unscoped token response, got %+v", resp.Tokens)
		}
		if tokens.claims[0].TenantID != uuid.Nil {
			t.Fatalf("expected uuid.Nil in claims, got %v", tokens.claims[0].TenantID)
		}
		if sessions.created[0].TenantID != uuid.Nil {
			t.Fatalf("expected uuid.Nil in session, got %v", sessions.created[0].TenantID)
		}
	})

	t.Run("multiple memberships with explicit tenant_id selects that tenant", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		sessions := &stubSessionsRepo{}
		tokens := &stubTokenService{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "Alpha", identitydomain.RoleOwner, true, identitydomain.TenantActive),
						makeMembershipWithTenant(t, user.ID(), tenantB, "Beta", identitydomain.RoleMember, true, identitydomain.TenantActive),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{},
			IDs:          &stubIDGen{},
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct",
			TenantID: tenantB.String(),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.TenantSelectionRequired {
			t.Fatal("expected TenantSelectionRequired to be false")
		}
		if resp.Tokens.TenantID != tenantB.String() || resp.Tokens.Role != "member" {
			t.Fatalf("unexpected token scope: %+v", resp.Tokens)
		}
	})

	t.Run("zero active memberships issues unscoped token without tenant selection", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		sessions := &stubSessionsRepo{}
		tokens := &stubTokenService{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "InactiveMembership", identitydomain.RoleOwner, false, identitydomain.TenantActive),
						makeMembershipWithTenant(t, user.ID(), tenantB, "SuspendedTenant", identitydomain.RoleOwner, true, identitydomain.TenantSuspended),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{},
			IDs:          &stubIDGen{},
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.TenantSelectionRequired {
			t.Fatal("expected TenantSelectionRequired to be false")
		}
		if resp.Tokens.TenantID != "" || resp.Tokens.Role != "" {
			t.Fatalf("expected unscoped token response, got %+v", resp.Tokens)
		}
	})

	t.Run("wrong tenant returns ErrNotAMember and creates no session", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		sessions := &stubSessionsRepo{}
		tokens := &stubTokenService{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "Alpha", identitydomain.RoleOwner, true, identitydomain.TenantActive),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{},
			IDs:          &stubIDGen{},
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct",
			TenantID: otherTenant.String(),
		})
		if !errors.Is(err, identitydomain.ErrNotAMember) {
			t.Fatalf("expected ErrNotAMember, got %v", err)
		}
		if resp != nil {
			t.Fatalf("expected nil response, got %+v", resp)
		}
		if len(sessions.created) != 0 {
			t.Fatalf("expected 0 created sessions, got %d", len(sessions.created))
		}
		if len(tokens.claims) != 0 {
			t.Fatalf("expected 0 signed tokens, got %d", len(tokens.claims))
		}
	})

	t.Run("inactive membership or inactive tenant returns ErrNotAMember", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		sessions := &stubSessionsRepo{}
		tokens := &stubTokenService{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "InactiveMembership", identitydomain.RoleOwner, false, identitydomain.TenantActive),
						makeMembershipWithTenant(t, user.ID(), tenantB, "InactiveTenant", identitydomain.RoleOwner, true, identitydomain.TenantInactive),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{},
			IDs:          &stubIDGen{},
		})

		for _, target := range []uuid.UUID{tenantA, tenantB} {
			_, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
				Email:    "user@example.com",
				Password: "correct",
				TenantID: target.String(),
			})
			if !errors.Is(err, identitydomain.ErrNotAMember) {
				t.Fatalf("tenant %s: expected ErrNotAMember, got %v", target, err)
			}
		}
		if len(sessions.created) != 0 || len(tokens.claims) != 0 {
			t.Fatalf("expected no sessions or tokens, got sessions=%d tokens=%d", len(sessions.created), len(tokens.claims))
		}
	})

	t.Run("malformed tenant_id returns ErrTenantNotFound", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		sessions := &stubSessionsRepo{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return nil, nil
				},
			},
			Sessions: sessions,
			Hasher:   &spyHasher{},
		})

		_, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct",
			TenantID: "not-a-uuid",
		})
		if !errors.Is(err, identityout.ErrTenantNotFound) {
			t.Fatalf("expected ErrTenantNotFound, got %v", err)
		}
		if len(sessions.created) != 0 {
			t.Fatalf("expected 0 created sessions, got %d", len(sessions.created))
		}
	})
}

func TestLogin_TokenIssuanceOrderingAndFailures(t *testing.T) {
	tenantA := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	t.Run("signs access token before persisting refresh session", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		var events []string
		sessions := &stubSessionsRepo{events: &events}
		tokens := &stubTokenService{events: &events}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "Alpha", identitydomain.RoleOwner, true, identitydomain.TenantActive),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{},
			IDs:          &stubIDGen{},
		})

		if _, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct",
		}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(events) != 2 || events[0] != "tokens.generate" || events[1] != "sessions.create" {
			t.Fatalf("expected [tokens.generate sessions.create], got %v", events)
		}
	})

	t.Run("signing failure does not persist or orphan a refresh session", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		signErr := errors.New("signing key unavailable")
		var events []string
		sessions := &stubSessionsRepo{events: &events}
		tokens := &stubTokenService{
			events: &events,
			generateFn: func(context.Context, identityout.AccessTokenClaims) (*identityout.AccessToken, error) {
				return nil, signErr
			},
		}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "Alpha", identitydomain.RoleOwner, true, identitydomain.TenantActive),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{},
			IDs:          &stubIDGen{},
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct",
		})
		if !errors.Is(err, signErr) {
			t.Fatalf("expected %v, got %v", signErr, err)
		}
		if resp != nil {
			t.Fatalf("expected nil response, got %+v", resp)
		}
		if len(sessions.created) != 0 {
			t.Fatalf("expected 0 created sessions, got %d", len(sessions.created))
		}
		if len(sessions.revoked) != 0 {
			t.Fatalf("expected 0 revoke calls, got %d", len(sessions.revoked))
		}
	})

	t.Run("session persistence failure returns error and no tokens", func(t *testing.T) {
		user := makeTestUser(t, true, true)
		storeErr := identityout.ErrRefreshSessionStore
		sessions := &stubSessionsRepo{
			createFn: func(context.Context, identityout.CreateRefreshSession) error {
				return storeErr
			},
		}
		tokens := &stubTokenService{}

		portIn := mustNewUseCases(t, Config{}, Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			Tenants: &stubTenantRepo{
				listMemberships: func(context.Context, string) ([]identityout.MembershipWithTenant, error) {
					return []identityout.MembershipWithTenant{
						makeMembershipWithTenant(t, user.ID(), tenantA, "Alpha", identitydomain.RoleOwner, true, identitydomain.TenantActive),
					}, nil
				},
			},
			Sessions:     sessions,
			Tokens:       tokens,
			Hasher:       &spyHasher{},
			OpaqueTokens: &stubOpaqueTokens{},
			IDs:          &stubIDGen{},
		})

		resp, err := portIn.Login.Execute(context.Background(), identityin.LoginRequest{
			Email:    "user@example.com",
			Password: "correct",
		})
		if !errors.Is(err, storeErr) {
			t.Fatalf("expected %v, got %v", storeErr, err)
		}
		if resp != nil {
			t.Fatalf("expected nil response, got %+v", resp)
		}
	})
}

func TestNew_DummyHashSetupFailsClosed(t *testing.T) {
	t.Run("nil hasher returns error", func(t *testing.T) {
		portIn, err := New(Config{}, Dependencies{})
		if err == nil {
			t.Fatal("expected error when Hasher is nil")
		}
		if portIn != nil {
			t.Fatalf("expected nil PortIn, got %+v", portIn)
		}
	})

	t.Run("hashing error surfaces at startup", func(t *testing.T) {
		hashErr := errors.New("bcrypt entropy exhausted")
		portIn, err := New(Config{}, Dependencies{
			Hasher: &spyHasher{hashErr: hashErr},
		})
		if !errors.Is(err, hashErr) {
			t.Fatalf("expected %v, got %v", hashErr, err)
		}
		if portIn != nil {
			t.Fatalf("expected nil PortIn, got %+v", portIn)
		}
	})

	t.Run("empty hash surfaces at startup", func(t *testing.T) {
		portIn, err := New(Config{}, Dependencies{
			Hasher: &spyHasher{emptyHash: true},
		})
		if err == nil {
			t.Fatal("expected error when HashPassword returns empty string")
		}
		if portIn != nil {
			t.Fatalf("expected nil PortIn, got %+v", portIn)
		}
	})
}
