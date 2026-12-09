package platformin

import (
	"context"
	"time"
)

// ─────────────────────────────────────────────────────────────
// Requests and responses
// ─────────────────────────────────────────────────────────────

type LoginRequest struct {
	Email     string
	Password  string
	IP        string
	UserAgent string
}

type RefreshRequest struct {
	RefreshToken string
	IP           string
	UserAgent    string
}

type LogoutRequest struct {
	RefreshToken string
	IP           string
	UserAgent    string
}

type LogoutAllRequest struct {
	UserID    string
	IP        string
	UserAgent string
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

type PlatformUserResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LoginResponse struct {
	Tokens *TokenResponse       `json:"tokens"`
	User   PlatformUserResponse `json:"user"`
}

type MeResponse struct {
	User PlatformUserResponse `json:"user"`
}

// ─────────────────────────────────────────────────────────────
// Use case interfaces
// ─────────────────────────────────────────────────────────────

type LoginUseCase interface {
	Execute(ctx context.Context, req LoginRequest) (*LoginResponse, error)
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

type GetMeUseCase interface {
	Execute(ctx context.Context, userID string) (*MeResponse, error)
}

// PortIn aggregates the platform use cases behind one injectable surface.
type PortIn struct {
	Login     LoginUseCase
	Refresh   RefreshUseCase
	Logout    LogoutUseCase
	LogoutAll LogoutAllUseCase
	GetMe     GetMeUseCase
}
