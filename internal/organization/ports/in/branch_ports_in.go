package organizationin

import (
	"context"
	"time"
)

// ─────────────────────────────────────────────────────────────
// Requests and responses
// ─────────────────────────────────────────────────────────────

type CreateBranchRequest struct {
	Name           string
	City           string
	State          string
	CountryCode    string
	AddressLine1   string
	AddressLine2   string
	Latitude       float64
	Longitude      float64
	GeofenceRadius int
	GeofenceMode   string
	Timezone       string
}

type UpdateBranchRequest struct {
	Name           string
	City           string
	State          string
	CountryCode    string
	AddressLine1   string
	AddressLine2   string
	Latitude       float64
	Longitude      float64
	GeofenceRadius int
	GeofenceMode   string
	Timezone       string
	IsActive       bool
}

type BranchResponse struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	Name           string    `json:"name"`
	City           string    `json:"city"`
	State          string    `json:"state"`
	CountryCode    string    `json:"country_code"`
	CountryName    string    `json:"country_name"`
	AddressLine1   string    `json:"address_line1"`
	AddressLine2   string    `json:"address_line2,omitempty"`
	Latitude       float64   `json:"latitude"`
	Longitude      float64   `json:"longitude"`
	GeofenceRadius int       `json:"geofence_radius"`
	GeofenceMode   string    `json:"geofence_mode"`
	Timezone       string    `json:"timezone"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

const (
	ListBranchesDefaultLimit = 100
	ListBranchesMaxLimit     = 100
)

type ListBranchesRequest struct {
	Limit  int
	Offset int
}

// Page returns normalized pagination values so repositories always receive a
// bounded limit and a non-negative offset.
func (r ListBranchesRequest) Page() (limit, offset int) {
	limit = r.Limit
	if limit <= 0 {
		limit = ListBranchesDefaultLimit
	}
	if limit > ListBranchesMaxLimit {
		limit = ListBranchesMaxLimit
	}
	offset = r.Offset
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

type ListBranchesResponse struct {
	Branches []BranchResponse `json:"branches"`
	Total    int              `json:"total"`
}

// ─────────────────────────────────────────────────────────────
// Use case interfaces
// ─────────────────────────────────────────────────────────────

type CreateBranchUseCase interface {
	Execute(ctx context.Context, req CreateBranchRequest) (*BranchResponse, error)
}

type GetBranchUseCase interface {
	Execute(ctx context.Context, branchID string) (*BranchResponse, error)
}

type ListBranchesUseCase interface {
	Execute(ctx context.Context, req ListBranchesRequest) (*ListBranchesResponse, error)
}

type UpdateBranchUseCase interface {
	Execute(ctx context.Context, branchID string, req UpdateBranchRequest) (*BranchResponse, error)
}

type ActivateBranchUseCase interface {
	Execute(ctx context.Context, branchID string) (*BranchResponse, error)
}

type DeactivateBranchUseCase interface {
	Execute(ctx context.Context, branchID string) (*BranchResponse, error)
}

// PortIn aggregates the organization branch use cases behind one injectable
// surface.
type BranchPortIn struct {
	CreateBranch     CreateBranchUseCase
	GetBranch        GetBranchUseCase
	ListBranches     ListBranchesUseCase
	UpdateBranch     UpdateBranchUseCase
	ActivateBranch   ActivateBranchUseCase
	DeactivateBranch DeactivateBranchUseCase
}
