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

func TestCreateBranchSuccess(t *testing.T) {
	t.Parallel()

	portIn, repo, transactions, ids := newTestPort(t)

	response, err := portIn.CreateBranch.Execute(testContext(), validCreateRequest())
	if err != nil {
		t.Fatalf("CreateBranch.Execute() unexpected error = %v", err)
	}

	if response.ID != "obr-generated" {
		t.Errorf("ID = %q, want %q", response.ID, "obr-generated")
	}
	if response.TenantID != testTenantID {
		t.Errorf("TenantID = %q, want %q", response.TenantID, testTenantID)
	}
	if response.Name != "Lagos Headquarters" {
		t.Errorf("Name = %q, want %q", response.Name, "Lagos Headquarters")
	}
	if response.City != "Lagos" || response.State != "Lagos" {
		t.Errorf("City/State = %q/%q, want Lagos/Lagos", response.City, response.State)
	}
	if response.CountryCode != "NG" || response.CountryName != "Nigeria" {
		t.Errorf("Country = %q/%q, want NG/Nigeria", response.CountryCode, response.CountryName)
	}
	if response.AddressLine1 != "1 Marina Road" || response.AddressLine2 != "Victoria Island" {
		t.Errorf("Address = %q/%q", response.AddressLine1, response.AddressLine2)
	}
	if response.Latitude != 6.4550575 || response.Longitude != 3.3845612 {
		t.Errorf("Location = %v/%v", response.Latitude, response.Longitude)
	}
	if response.GeofenceRadius != 100 {
		t.Errorf("GeofenceRadius = %d, want 100", response.GeofenceRadius)
	}
	if response.GeofenceMode != string(branchdomain.GeofenceModeStrict) {
		t.Errorf("GeofenceMode = %q, want %q", response.GeofenceMode, branchdomain.GeofenceModeStrict)
	}
	if response.Timezone != "Africa/Lagos" {
		t.Errorf("Timezone = %q, want %q", response.Timezone, "Africa/Lagos")
	}
	if !response.IsActive {
		t.Error("IsActive = false, want true")
	}
	if response.CreatedAt.IsZero() || response.UpdatedAt.IsZero() {
		t.Error("timestamps must be set")
	}

	if transactions.calls != 1 {
		t.Errorf("transaction calls = %d, want 1", transactions.calls)
	}
	if len(ids.prefixes) != 1 || ids.prefixes[0] != shareddomain.OrganizationBranchIDPrefix {
		t.Errorf("generated prefixes = %v, want [%s]", ids.prefixes, shareddomain.OrganizationBranchIDPrefix)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("saved branches = %d, want 1", len(repo.saved))
	}
	if repo.saved[0].ID() != "obr-generated" || repo.saved[0].TenantID() != testTenantID {
		t.Errorf("saved branch id/tenant = %q/%q", repo.saved[0].ID(), repo.saved[0].TenantID())
	}
	if repo.saved[0].GeofenceMode() != branchdomain.GeofenceModeStrict {
		t.Errorf("saved GeofenceMode = %q, want %q", repo.saved[0].GeofenceMode(), branchdomain.GeofenceModeStrict)
	}
}

func TestCreateBranchGeofenceMode(t *testing.T) {
	t.Parallel()

	t.Run("defaults empty geofence mode to strict", func(t *testing.T) {
		t.Parallel()

		portIn, repo, _, _ := newTestPort(t)
		req := validCreateRequest()
		req.GeofenceMode = ""

		response, err := portIn.CreateBranch.Execute(testContext(), req)
		if err != nil {
			t.Fatalf("CreateBranch.Execute() unexpected error = %v", err)
		}
		if response.GeofenceMode != string(branchdomain.GeofenceModeStrict) {
			t.Errorf("GeofenceMode = %q, want %q", response.GeofenceMode, branchdomain.GeofenceModeStrict)
		}
		if repo.saved[0].GeofenceMode() != branchdomain.GeofenceModeStrict {
			t.Errorf("saved GeofenceMode = %q, want %q", repo.saved[0].GeofenceMode(), branchdomain.GeofenceModeStrict)
		}
	})

	t.Run("accepts flexible geofence mode", func(t *testing.T) {
		t.Parallel()

		portIn, repo, _, _ := newTestPort(t)
		req := validCreateRequest()
		req.GeofenceMode = string(branchdomain.GeofenceModeFlexible)

		response, err := portIn.CreateBranch.Execute(testContext(), req)
		if err != nil {
			t.Fatalf("CreateBranch.Execute() unexpected error = %v", err)
		}
		if response.GeofenceMode != string(branchdomain.GeofenceModeFlexible) {
			t.Errorf("GeofenceMode = %q, want %q", response.GeofenceMode, branchdomain.GeofenceModeFlexible)
		}
		if repo.saved[0].GeofenceMode() != branchdomain.GeofenceModeFlexible {
			t.Errorf("saved GeofenceMode = %q, want %q", repo.saved[0].GeofenceMode(), branchdomain.GeofenceModeFlexible)
		}
	})
}

func TestCreateBranchMissingTenantContext(t *testing.T) {
	t.Parallel()

	portIn, repo, transactions, _ := newTestPort(t)
	repo.getByNameFn = func(context.Context, string) (*branchdomain.Branch, error) {
		t.Fatal("repository must not be called without a tenant context")
		return nil, nil
	}

	_, err := portIn.CreateBranch.Execute(context.Background(), validCreateRequest())
	if !errors.Is(err, organizationout.ErrTenantContextRequired) {
		t.Fatalf("error = %v, want %v", err, organizationout.ErrTenantContextRequired)
	}
	if transactions.calls != 0 {
		t.Errorf("transaction calls = %d, want 0", transactions.calls)
	}
}

func TestCreateBranchDuplicateName(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repo.getByNameFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return branchFixture(t, "Lagos Headquarters", true), nil
	}

	_, err := portIn.CreateBranch.Execute(testContext(), validCreateRequest())
	if !errors.Is(err, organizationout.ErrBranchNameAlreadyExists) {
		t.Fatalf("error = %v, want %v", err, organizationout.ErrBranchNameAlreadyExists)
	}
	if len(repo.saved) != 0 {
		t.Error("duplicate branch must not be saved")
	}
}

func TestCreateBranchLookupError(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	lookupErr := errors.New("lookup failed")
	repo.getByNameFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return nil, lookupErr
	}

	_, err := portIn.CreateBranch.Execute(testContext(), validCreateRequest())
	if !errors.Is(err, lookupErr) {
		t.Fatalf("error = %v, want %v", err, lookupErr)
	}
}

func TestCreateBranchIDGenerationError(t *testing.T) {
	t.Parallel()

	portIn, _, _, ids := newTestPort(t)
	idErr := errors.New("id generation failed")
	ids.err = idErr

	_, err := portIn.CreateBranch.Execute(testContext(), validCreateRequest())
	if !errors.Is(err, idErr) {
		t.Fatalf("error = %v, want %v", err, idErr)
	}
}

func TestCreateBranchValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mutate  func(*organizationin.CreateBranchRequest)
		wantErr error
	}{
		{
			name:    "empty name",
			mutate:  func(r *organizationin.CreateBranchRequest) { r.Name = "" },
			wantErr: branchdomain.ErrInvalidBranchName,
		},
		{
			name:    "empty city",
			mutate:  func(r *organizationin.CreateBranchRequest) { r.City = "" },
			wantErr: branchdomain.ErrInvalidBranchCity,
		},
		{
			name:    "empty state",
			mutate:  func(r *organizationin.CreateBranchRequest) { r.State = "" },
			wantErr: branchdomain.ErrInvalidBranchState,
		},
		{
			name:    "invalid country",
			mutate:  func(r *organizationin.CreateBranchRequest) { r.CountryCode = "ZZ" },
			wantErr: shareddomain.ErrInvalidCountry,
		},
		{
			name:    "empty address",
			mutate:  func(r *organizationin.CreateBranchRequest) { r.AddressLine1 = "" },
			wantErr: branchdomain.ErrInvalidBranchAddress,
		},
		{
			name:    "invalid location",
			mutate:  func(r *organizationin.CreateBranchRequest) { r.GeofenceRadius = 0 },
			wantErr: shareddomain.ErrInvalidLocation,
		},
		{
			name:    "invalid geofence mode",
			mutate:  func(r *organizationin.CreateBranchRequest) { r.GeofenceMode = "INVALID" },
			wantErr: branchdomain.ErrInvalidGeofenceMode,
		},
		{
			name:    "invalid timezone",
			mutate:  func(r *organizationin.CreateBranchRequest) { r.Timezone = "Mars/Olympus_Mons" },
			wantErr: shareddomain.ErrInvalidTimezone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			portIn, repo, _, _ := newTestPort(t)
			req := validCreateRequest()
			tt.mutate(&req)

			_, err := portIn.CreateBranch.Execute(testContext(), req)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if len(repo.saved) != 0 {
				t.Error("invalid branch must not be saved")
			}
		})
	}
}

func TestCreateBranchSaveError(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	saveErr := errors.New("save failed")
	repo.saveFn = func(context.Context, *branchdomain.Branch) error { return saveErr }

	_, err := portIn.CreateBranch.Execute(testContext(), validCreateRequest())
	if !errors.Is(err, saveErr) {
		t.Fatalf("error = %v, want %v", err, saveErr)
	}
}
