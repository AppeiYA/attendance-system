package identityin

import (
	"context"
	"time"
)

// ─────────────────────────────────────────────────────────────
// Requests and responses
// ─────────────────────────────────────────────────────────────

type RegisterRequest struct {
	Email       string
	Password    string
	FirstName   string
	LastName    string
	PhoneNumber string
	TenantName  string
	IP          string
	UserAgent   string
}

type RegisterResponse struct {
	UserID string `json:"user_id"`
}

type ProvisionUserFromInvitationRequest struct {
	MembershipID string
	TenantID     string
	Email        string
	PhoneNumber  string
	FirstName    string
	LastName     string
	// Password is validated and hashed by the identity use case and must never
	// be logged or persisted in plaintext.
	Password string
}

type ProvisionUserFromInvitationResponse struct {
	UserID       string
	MembershipID string
}

type VerifyEmailRequest struct {
	Token     string
	IP        string
	UserAgent string
}

type ResendVerificationRequest struct {
	Email     string
	IP        string
	UserAgent string
}

type LoginRequest struct {
	Email     string
	Password  string
	TenantID  string
	IP        string
	UserAgent string
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	TenantID     string `json:"tenant_id,omitempty"`
	Role         string `json:"role,omitempty"`
}

type TenantSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
	Role string `json:"role"`
}

type LoginResponse struct {
	Tokens                  *TokenResponse  `json:"tokens,omitempty"`
	TenantSelectionRequired bool            `json:"tenant_selection_required"`
	Tenants                 []TenantSummary `json:"tenants,omitempty"`
}

type SelectTenantRequest struct {
	UserID       string
	TenantID     string
	RefreshToken string
	IP           string
	UserAgent    string
}

type RefreshRequest struct {
	RefreshToken string
	IP           string
	UserAgent    string
}

type LogoutRequest struct {
	RefreshToken string
}

type LogoutAllRequest struct {
	UserID string
}

type ForgotPasswordRequest struct {
	Email     string
	IP        string
	UserAgent string
}

type ResetPasswordRequest struct {
	Token     string
	Password  string
	IP        string
	UserAgent string
}

type ChangePasswordRequest struct {
	UserID          string
	CurrentPassword string
	NewPassword     string
	IP              string
	UserAgent       string
}

type UserResponse struct {
	ID              string    `json:"id"`
	Email           string    `json:"email"`
	FirstName       string    `json:"first_name"`
	LastName        string    `json:"last_name"`
	PhoneNumber     string    `json:"phone_number,omitempty"`
	IsEmailVerified bool      `json:"is_email_verified"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type MeResponse struct {
	User    UserResponse    `json:"user"`
	Tenants []TenantSummary `json:"tenants"`
}

type UpdateMeRequest struct {
	UserID      string
	FirstName   string
	LastName    string
	PhoneNumber string
}

type SessionResponse struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	UserAgent  string    `json:"user_agent,omitempty"`
	IP         string    `json:"ip,omitempty"`
	Current    bool      `json:"current"`
}

type ListSessionsResponse struct {
	Sessions []SessionResponse `json:"sessions"`
}

// ─────────────────────────────────────────────────────────────
// Use case interfaces
// ─────────────────────────────────────────────────────────────

type RegisterUseCase interface {
	Execute(ctx context.Context, req RegisterRequest) (*RegisterResponse, error)
}

type ProvisionUserFromInvitationUseCase interface {
	Execute(ctx context.Context, req ProvisionUserFromInvitationRequest) (*ProvisionUserFromInvitationResponse, error)
}

type VerifyEmailUseCase interface {
	Execute(ctx context.Context, req VerifyEmailRequest) error
}

type ResendVerificationUseCase interface {
	Execute(ctx context.Context, req ResendVerificationRequest) error
}

type LoginUseCase interface {
	Execute(ctx context.Context, req LoginRequest) (*LoginResponse, error)
}

type SelectTenantUseCase interface {
	Execute(ctx context.Context, req SelectTenantRequest) (*TokenResponse, error)
}

type RefreshUseCase interface {
	Execute(ctx context.Context, req RefreshRequest) (*TokenResponse, error)
}

type LogoutUseCase interface {
	Execute(ctx context.Context, req LogoutRequest) error
}

type LogoutAllUseCase interface {
	Execute(ctx context.Context, req LogoutAllRequest) error
}

type ForgotPasswordUseCase interface {
	Execute(ctx context.Context, req ForgotPasswordRequest) error
}

type ResetPasswordUseCase interface {
	Execute(ctx context.Context, req ResetPasswordRequest) error
}

type ChangePasswordUseCase interface {
	Execute(ctx context.Context, req ChangePasswordRequest) error
}

type GetMeUseCase interface {
	Execute(ctx context.Context, userID string) (*MeResponse, error)
}

type UpdateMeUseCase interface {
	Execute(ctx context.Context, req UpdateMeRequest) (*UserResponse, error)
}

type ListSessionsUseCase interface {
	Execute(ctx context.Context, userID, currentSessionID string) (*ListSessionsResponse, error)
}

type RevokeSessionUseCase interface {
	Execute(ctx context.Context, userID, sessionID string) error
}

type CleanupUseCase interface {
	Execute(ctx context.Context) (int64, error)
}

// PortIn aggregates the Phase 1 identity use cases behind one injectable
// surface. Adapters depend on this struct, never on the concrete use cases.
type PortIn struct {
	Register                    RegisterUseCase
	ProvisionUserFromInvitation ProvisionUserFromInvitationUseCase
	VerifyEmail                 VerifyEmailUseCase
	ResendVerification          ResendVerificationUseCase
	Login                       LoginUseCase
	SelectTenant                SelectTenantUseCase
	Refresh                     RefreshUseCase
	Logout                      LogoutUseCase
	LogoutAll                   LogoutAllUseCase
	ForgotPassword              ForgotPasswordUseCase
	ResetPassword               ResetPasswordUseCase
	ChangePassword              ChangePasswordUseCase
	GetMe                       GetMeUseCase
	UpdateMe                    UpdateMeUseCase
	ListSessions                ListSessionsUseCase
	RevokeSession               RevokeSessionUseCase
	Cleanup                     CleanupUseCase
}
