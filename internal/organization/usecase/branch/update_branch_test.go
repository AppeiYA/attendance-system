package branchusecase

import (
	"context"
	"errors"
	"testing"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

func TestUpdateBranchSuccess(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	existing := branchFixture(t, "Old Name", true)
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return existing, nil
	}
	lookupCalls := 0
	repo.getByNameFn = func(_ context.Context, name string) (*branchdomain.Branch, error) {
		lookupCalls++
		if name != "New Name" {
			t.Fatalf("GetBranchByName() name = %q, want %q", name, "New Name")
		}
		return nil, organizationout.ErrBranchNotFound
	}

	req := validUpdateRequest("New Name", false)
	req.GeofenceMode = string(branchdomain.GeofenceModeFlexible)
	response, err := portIn.UpdateBranch.Execute(
		testContext(),
		testBranchID,
		req,
	)
	if err != nil {
		t.Fatalf("UpdateBranch.Execute() unexpected error = %v", err)
	}

	if response.Name != "New Name" {
		t.Errorf("Name = %q, want %q", response.Name, "New Name")
	}
	if response.City != "Lagos" || response.CountryCode != "NG" {
		t.Errorf("City/Country = %q/%q", response.City, response.CountryCode)
	}
	if response.GeofenceMode != string(branchdomain.GeofenceModeFlexible) {
		t.Errorf("GeofenceMode = %q, want %q", response.GeofenceMode, branchdomain.GeofenceModeFlexible)
	}
	if response.IsActive {
		t.Error("IsActive = true, want false")
	}
	if !response.CreatedAt.Equal(existing.CreatedAt()) {
		t.Errorf("CreatedAt = %v, want %v", response.CreatedAt, existing.CreatedAt())
	}
	if !response.UpdatedAt.After(existing.UpdatedAt()) {
		t.Errorf("UpdatedAt = %v, want after %v", response.UpdatedAt, existing.UpdatedAt())
	}
	if lookupCalls != 1 {
		t.Errorf("name lookups = %d, want 1", lookupCalls)
	}
	if len(repo.updated) != 1 {
		t.Fatalf("updated branches = %d, want 1", len(repo.updated))
	}
	if repo.updated[0].Name().Value() != "New Name" || repo.updated[0].IsActive() {
		t.Error("updated branch does not match the request")
	}
	if repo.updated[0].GeofenceMode() != branchdomain.GeofenceModeFlexible {
		t.Errorf("updated GeofenceMode = %q, want %q", repo.updated[0].GeofenceMode(), branchdomain.GeofenceModeFlexible)
	}
}

func TestUpdateBranchPreservesGeofenceModeWhenOmitted(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	base := branchFixture(t, "Lagos Headquarters", true)
	existing, err := branchdomain.ReconstituteBranch(
		base.ID(),
		base.TenantID(),
		base.Name().Value(),
		base.City().Value(),
		base.State().Value(),
		base.Country().Code(),
		base.Address().Line1(),
		base.Address().Line2(),
		base.Location().Latitude(),
		base.Location().Longitude(),
		base.Location().GeofenceRadius(),
		string(branchdomain.GeofenceModeFlexible),
		base.Timezone().Value(),
		base.IsActive(),
		base.CreatedAt(),
		base.UpdatedAt(),
	)
	if err != nil {
		t.Fatalf("ReconstituteBranch: %v", err)
	}
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return existing, nil
	}

	req := validUpdateRequest("Lagos Headquarters", true)
	req.GeofenceMode = ""
	response, err := portIn.UpdateBranch.Execute(testContext(), testBranchID, req)
	if err != nil {
		t.Fatalf("UpdateBranch.Execute() unexpected error = %v", err)
	}
	if response.GeofenceMode != string(branchdomain.GeofenceModeFlexible) {
		t.Errorf("GeofenceMode = %q, want %q", response.GeofenceMode, branchdomain.GeofenceModeFlexible)
	}
	if repo.updated[0].GeofenceMode() != branchdomain.GeofenceModeFlexible {
		t.Errorf("updated GeofenceMode = %q, want %q", repo.updated[0].GeofenceMode(), branchdomain.GeofenceModeFlexible)
	}
}

func TestUpdateBranchSameNameSkipsLookup(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	existing := branchFixture(t, "Lagos Headquarters", true)
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return existing, nil
	}
	repo.getByNameFn = func(context.Context, string) (*branchdomain.Branch, error) {
		t.Fatal("name lookup must be skipped when the name is unchanged")
		return nil, nil
	}

	response, err := portIn.UpdateBranch.Execute(
		testContext(),
		testBranchID,
		validUpdateRequest("Lagos Headquarters", true),
	)
	if err != nil {
		t.Fatalf("UpdateBranch.Execute() unexpected error = %v", err)
	}
	if response.Name != "Lagos Headquarters" {
		t.Errorf("Name = %q, want %q", response.Name, "Lagos Headquarters")
	}
}

func TestUpdateBranchNameConflict(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	existing := branchFixture(t, "Old Name", true)
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return existing, nil
	}
	repo.getByNameFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return branchFixtureWithID(t, "obr-2", "New Name", true), nil
	}

	_, err := portIn.UpdateBranch.Execute(
		testContext(),
		testBranchID,
		validUpdateRequest("New Name", true),
	)
	if !errors.Is(err, organizationout.ErrBranchNameAlreadyExists) {
		t.Fatalf("error = %v, want %v", err, organizationout.ErrBranchNameAlreadyExists)
	}
	if len(repo.updated) != 0 {
		t.Error("conflicting branch must not be updated")
	}
}

func TestUpdateBranchLookupError(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	existing := branchFixture(t, "Old Name", true)
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return existing, nil
	}
	lookupErr := errors.New("lookup failed")
	repo.getByNameFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return nil, lookupErr
	}

	_, err := portIn.UpdateBranch.Execute(
		testContext(),
		testBranchID,
		validUpdateRequest("New Name", true),
	)
	if !errors.Is(err, lookupErr) {
		t.Fatalf("error = %v, want %v", err, lookupErr)
	}
}

func TestUpdateBranchEmptyID(t *testing.T) {
	t.Parallel()

	portIn, _, transactions, _ := newTestPort(t)

	_, err := portIn.UpdateBranch.Execute(testContext(), "", validUpdateRequest("New Name", true))
	if !errors.Is(err, organizationout.ErrBranchNotFound) {
		t.Fatalf("error = %v, want %v", err, organizationout.ErrBranchNotFound)
	}
	if transactions.calls != 0 {
		t.Errorf("transaction calls = %d, want 0", transactions.calls)
	}
}

func TestUpdateBranchRepositoryError(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repoErr := errors.New("repository failed")
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return nil, repoErr
	}

	_, err := portIn.UpdateBranch.Execute(
		testContext(),
		testBranchID,
		validUpdateRequest("New Name", true),
	)
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want %v", err, repoErr)
	}
}

func TestUpdateBranchValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mutate  func(*organizationin.UpdateBranchRequest)
		wantErr error
	}{
		{
			name:    "empty name",
			mutate:  func(r *organizationin.UpdateBranchRequest) { r.Name = "" },
			wantErr: branchdomain.ErrInvalidBranchName,
		},
		{
			name:    "empty city",
			mutate:  func(r *organizationin.UpdateBranchRequest) { r.City = "" },
			wantErr: branchdomain.ErrInvalidBranchCity,
		},
		{
			name:    "empty state",
			mutate:  func(r *organizationin.UpdateBranchRequest) { r.State = "" },
			wantErr: branchdomain.ErrInvalidBranchState,
		},
		{
			name:    "invalid country",
			mutate:  func(r *organizationin.UpdateBranchRequest) { r.CountryCode = "ZZ" },
			wantErr: shareddomain.ErrInvalidCountry,
		},
		{
			name:    "empty address",
			mutate:  func(r *organizationin.UpdateBranchRequest) { r.AddressLine1 = "" },
			wantErr: branchdomain.ErrInvalidBranchAddress,
		},
		{
			name:    "invalid location",
			mutate:  func(r *organizationin.UpdateBranchRequest) { r.Latitude = 90.01 },
			wantErr: shareddomain.ErrInvalidLocation,
		},
		{
			name:    "invalid geofence mode",
			mutate:  func(r *organizationin.UpdateBranchRequest) { r.GeofenceMode = "INVALID" },
			wantErr: branchdomain.ErrInvalidGeofenceMode,
		},
		{
			name:    "invalid timezone",
			mutate:  func(r *organizationin.UpdateBranchRequest) { r.Timezone = "Mars/Olympus_Mons" },
			wantErr: shareddomain.ErrInvalidTimezone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			portIn, repo, _, _ := newTestPort(t)
			existing := branchFixture(t, "Lagos Headquarters", true)
			repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
				return existing, nil
			}
			req := validUpdateRequest("Lagos Headquarters", true)
			tt.mutate(&req)

			_, err := portIn.UpdateBranch.Execute(testContext(), testBranchID, req)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if len(repo.updated) != 0 {
				t.Error("invalid branch must not be updated")
			}
		})
	}
}

func TestUpdateBranchUpdateError(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return branchFixture(t, "Lagos Headquarters", true), nil
	}
	updateErr := errors.New("update failed")
	repo.updateFn = func(context.Context, *branchdomain.Branch) error { return updateErr }

	_, err := portIn.UpdateBranch.Execute(
		testContext(),
		testBranchID,
		validUpdateRequest("Lagos Headquarters", false),
	)
	if !errors.Is(err, updateErr) {
		t.Fatalf("error = %v, want %v", err, updateErr)
	}
}
