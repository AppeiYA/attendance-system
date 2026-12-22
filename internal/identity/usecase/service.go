// Package usecase implements the identity application services. It depends
// only on the identity ports and the shared domain types: no Gin, sqlx or
// Redis imports are allowed here.
package usecase

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	"github.com/google/uuid"

	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

// Config carries the identity timings the use cases need. It is a plain value
// struct so the application layer never depends on the config package.
type Config struct {
	VerificationTokenTTL         time.Duration
	VerificationResendCooldown   time.Duration
	PasswordResetTokenTTL        time.Duration
	PasswordResetRequestCooldown time.Duration
	PasswordResetMaxPerHour      int
	MaxActiveSessions            int
	CleanupRetention             time.Duration
}

// Dependencies groups the outbound ports the identity use cases require.
type Dependencies struct {
	Users               identityout.UsersRepository
	Tenants             identityout.TenantRepository
	VerificationTokens  identityout.TokenRepository
	PasswordResetTokens identityout.TokenRepository
	Sessions            identityout.RefreshSessionRepository
	Tokens              identityout.AccessTokenService
	Hasher              identityout.PasswordHasher
	OpaqueTokens        identityout.OpaqueTokenGenerator
	IDs                 identityout.IDGenerator
	EmailEnqueuer       identityout.EmailEnqueuer
	Transactions        identityout.TransactionManager
	Logger              *slog.Logger
}

type deps struct {
	cfg Config
	Dependencies

	dummyPasswordHash string
}

func newDeps(cfg Config, dependencies Dependencies) (*deps, error) {
	if cfg.PasswordResetMaxPerHour <= 0 {
		cfg.PasswordResetMaxPerHour = 5
	}
	if cfg.MaxActiveSessions <= 0 {
		cfg.MaxActiveSessions = 5
	}
	if cfg.CleanupRetention <= 0 {
		cfg.CleanupRetention = 7 * 24 * time.Hour
	}

	d := &deps{cfg: cfg, Dependencies: dependencies}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	if d.Hasher == nil {
		return nil, customerrors.NewInternalServerError("identity usecase: password hasher is required")
	}
	// A real hash makes the "account not found" path spend the same bcrypt
	// work as a wrong password, so login timing does not reveal which emails
	// are registered. Fail startup rather than silently leaving it empty.
	hash, err := d.Hasher.HashPassword("timing-equalisation-placeholder")
	if err != nil {
		return nil, customerrors.WrapInternalServerError("identity usecase: generate dummy password hash", err)
	}
	if hash == "" {
		return nil, customerrors.NewInternalServerError("identity usecase: dummy password hash is empty")
	}
	d.dummyPasswordHash = hash
	return d, nil
}

// New builds every Phase 1 use case behind the PortIn surface.
func New(cfg Config, dependencies Dependencies) (*identityin.PortIn, error) {
	d, err := newDeps(cfg, dependencies)
	if err != nil {
		return nil, err
	}

	return &identityin.PortIn{
		Register:                    &registerUsecase{d: d},
		ProvisionUserFromInvitation: &provisionUserFromInvitationUsecase{d: d},
		VerifyEmail:                 &verifyEmailUsecase{d: d},
		ResendVerification:          &resendVerificationUsecase{d: d},
		Login:                       &loginUsecase{d: d},
		SelectTenant:                &selectTenantUsecase{d: d},
		Refresh:                     &refreshUsecase{d: d},
		Logout:                      &logoutUsecase{d: d},
		LogoutAll:                   &logoutAllUsecase{d: d},
		ForgotPassword:              &forgotPasswordUsecase{d: d},
		ResetPassword:               &resetPasswordUsecase{d: d},
		ChangePassword:              &changePasswordUsecase{d: d},
		GetMe:                       &getMeUsecase{d: d},
		UpdateMe:                    &updateMeUsecase{d: d},
		ListSessions:                &listSessionsUsecase{d: d},
		RevokeSession:               &revokeSessionUsecase{d: d},
		Cleanup:                     &cleanupUsecase{d: d},
	}, nil
}

// errInvalidCurrentPassword deliberately says only that the supplied current
// password is wrong; it does not confirm anything else about the account.
var errInvalidCurrentPassword = customerrors.NewBadRequestError("current password is incorrect")

// issueUserTokens creates a refresh session and a signed access token for the
// given tenant scope. A uuid.Nil tenant means the token is not tenant scoped
// yet (used while the user is choosing a tenant).
func (d *deps) issueUserTokens(
	ctx context.Context,
	user *identitydomain.User,
	tenantID uuid.UUID,
	role string,
	ip, userAgent string,
) (*identityin.TokenResponse, error) {
	rawRefresh, err := d.OpaqueTokens.Generate()
	if err != nil {
		return nil, err
	}
	tokenHash := d.OpaqueTokens.Hash(rawRefresh)

	sessionID, err := d.IDs.GenerateID(shareddomain.RefreshSessionIDPrefix)
	if err != nil {
		return nil, err
	}

	// Sign the access token before persisting the refresh session so a signing
	// failure cannot leave an orphaned refresh session in the store.
	accessToken, err := d.Tokens.GenerateUserToken(ctx, identityout.AccessTokenClaims{
		Subject:     user.ID(),
		Email:       user.Email().Value(),
		Role:        role,
		TenantID:    tenantID,
		SessionID:   sessionID,
		Type:        "user",
		AuthVersion: user.AuthVersion(),
	})
	if err != nil {
		return nil, err
	}

	created, err := d.Sessions.Create(ctx, identityout.CreateRefreshSession{
		SessionID:   sessionID,
		UserID:      user.ID(),
		TenantID:    tenantID,
		TokenHash:   tokenHash,
		UserAgent:   userAgent,
		IP:          ip,
		AuthVersion: user.AuthVersion(),
	})
	if err != nil {
		return nil, err
	}
	if created != nil && created.EvictedCount > 0 {
		// TODO(session-eviction-notification): notify the user that older
		// sessions were signed out automatically because MAX_ACTIVE_SESSIONS
		// was reached. Include created.Evicted (device/IP/last-used) in the
		// message once the notification pipeline exists.
	}

	response := &identityin.TokenResponse{
		AccessToken:  accessToken.Value,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    accessToken.ExpiresIn,
		Role:         role,
	}
	if tenantID != uuid.Nil {
		response.TenantID = tenantID.String()
	}
	return response, nil
}

func (d *deps) enqueueEmail(
	ctx context.Context,
	emailType identityout.EmailType,
	message identityout.EmailMessage,
) error {
	if d.EmailEnqueuer == nil {
		return customerrors.NewInternalServerError("identity usecase: email enqueuer is not configured")
	}
	return d.EmailEnqueuer.Enqueue(ctx, emailType, message)
}

func (d *deps) sendVerificationEmail(
	ctx context.Context,
	user *identitydomain.User,
	token string,
	expiresAt time.Time,
) error {
	message := identityout.EmailMessage{
		To:        user.Email().Value(),
		Token:     token,
		ExpiresAt: expiresAt,
	}
	return d.enqueueEmail(ctx, identityout.EmailTypeVerification, message)
}

func (d *deps) sendPasswordResetEmail(ctx context.Context, user *identitydomain.User, token string, expiresAt time.Time) error {
	message := identityout.EmailMessage{
		To:        user.Email().Value(),
		Token:     token,
		ExpiresAt: expiresAt,
	}
	return d.enqueueEmail(ctx, identityout.EmailTypePasswordReset, message)
}

// activeMemberships filters out memberships whose tenant is not active.
func activeMemberships(all []identityout.MembershipWithTenant) []identityout.MembershipWithTenant {
	active := make([]identityout.MembershipWithTenant, 0, len(all))
	for _, item := range all {
		if item.Membership == nil || item.Tenant == nil {
			continue
		}
		if item.Membership.IsActive() && item.Tenant.IsActive() {
			active = append(active, item)
		}
	}
	return active
}

func tenantSummaries(memberships []identityout.MembershipWithTenant) []identityin.TenantSummary {
	summaries := make([]identityin.TenantSummary, 0, len(memberships))
	for _, item := range memberships {
		summaries = append(summaries, identityin.TenantSummary{
			ID:   item.Tenant.ID().String(),
			Name: item.Tenant.Name(),
			Slug: item.Tenant.Slug(),
			Role: string(item.Membership.Role()),
		})
	}
	return summaries
}

func findMembership(
	memberships []identityout.MembershipWithTenant,
	tenantID uuid.UUID,
) (identityout.MembershipWithTenant, bool) {
	for _, item := range memberships {
		if item.Membership != nil && item.Membership.TenantID() == tenantID {
			return item, true
		}
	}
	return identityout.MembershipWithTenant{}, false
}

func userResponse(user *identitydomain.User) identityin.UserResponse {
	phone := ""
	if user.PhoneNumber() != nil {
		phone = user.PhoneNumber().Value()
	}
	return identityin.UserResponse{
		ID:              user.ID(),
		Email:           user.Email().Value(),
		FirstName:       user.FirstName().Value(),
		LastName:        user.LastName().Value(),
		PhoneNumber:     phone,
		IsEmailVerified: user.IsEmailVerified(),
		IsActive:        user.IsActive(),
		CreatedAt:       user.CreatedAt(),
		UpdatedAt:       user.UpdatedAt(),
	}
}

// tenantSlug turns a display name into a DNS-safe slug and appends a short
// random suffix so two tenants with the same name do not collide.
func tenantSlug(name string, id uuid.UUID) string {
	var builder strings.Builder
	lastWasDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			builder.WriteRune(r)
			lastWasDash = false
		default:
			if !lastWasDash && builder.Len() > 0 {
				builder.WriteByte('-')
				lastWasDash = true
			}
		}
	}

	slug := strings.Trim(builder.String(), "-")
	if slug == "" {
		slug = "tenant"
	}
	if len(slug) > 40 {
		slug = strings.Trim(slug[:40], "-")
	}

	suffix := strings.ReplaceAll(id.String(), "-", "")[:8]
	return slug + "-" + suffix
}

func isNotFound(err error) bool {
	return errors.Is(err, identityout.ErrUserNotFound) ||
		errors.Is(err, identityout.ErrTenantNotFound) ||
		errors.Is(err, identityout.ErrMembershipNotFound) ||
		errors.Is(err, identityout.ErrTokenNotFound)
}
