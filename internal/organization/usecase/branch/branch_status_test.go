package branchusecase

import (
	"context"
	"errors"
	"testing"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
)

func TestDeactivateBranch(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return branchFixture(t, "Lagos Headquarters", true), nil
	}

	response, err := portIn.DeactivateBranch.Execute(testContext(), testBranchID)
	if err != nil {
		t.Fatalf("DeactivateBranch.Execute() unexpected error = %v", err)
	}

	if response.IsActive {
		t.Error("IsActive = true, want false")
	}
	if response.GeofenceMode != string(branchdomain.GeofenceModeStrict) {
		t.Errorf("GeofenceMode = %q, want %q", response.GeofenceMode, branchdomain.GeofenceModeStrict)
	}
	if len(repo.updated) != 1 {
		t.Fatalf("updated branches = %d, want 1", len(repo.updated))
	}
	if repo.updated[0].IsActive() {
		t.Error("persisted branch must be inactive")
	}
	if repo.updated[0].GeofenceMode() != branchdomain.GeofenceModeStrict {
		t.Errorf("persisted GeofenceMode = %q, want %q", repo.updated[0].GeofenceMode(), branchdomain.GeofenceModeStrict)
	}
	if !repo.updated[0].UpdatedAt().After(repo.updated[0].CreatedAt()) {
		t.Error("UpdatedAt must be after CreatedAt")
	}
}

func TestActivateBranch(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return branchFixture(t, "Lagos Headquarters", false), nil
	}

	response, err := portIn.ActivateBranch.Execute(testContext(), testBranchID)
	if err != nil {
		t.Fatalf("ActivateBranch.Execute() unexpected error = %v", err)
	}

	if !response.IsActive {
		t.Error("IsActive = false, want true")
	}
	if len(repo.updated) != 1 {
		t.Fatalf("updated branches = %d, want 1", len(repo.updated))
	}
	if !repo.updated[0].IsActive() {
		t.Error("persisted branch must be active")
	}
}

func TestSetBranchActiveIsIdempotent(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return branchFixture(t, "Lagos Headquarters", true), nil
	}

	response, err := portIn.DeactivateBranch.Execute(testContext(), testBranchID)
	if err != nil {
		t.Fatalf("DeactivateBranch.Execute() unexpected error = %v", err)
	}
	if response.IsActive {
		t.Error("IsActive = true, want false")
	}
	if len(repo.updated) != 1 {
		t.Fatalf("updated branches = %d, want 1", len(repo.updated))
	}

	// The returned fixture was already inactive, so a second deactivation is a
	// no-op rather than another write.
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return branchFixture(t, "Lagos Headquarters", false), nil
	}
	response, err = portIn.DeactivateBranch.Execute(testContext(), testBranchID)
	if err != nil {
		t.Fatalf("DeactivateBranch.Execute() second call error = %v", err)
	}
	if response.IsActive {
		t.Error("IsActive = true, want false")
	}
	if len(repo.updated) != 1 {
		t.Errorf("updated branches = %d, want 1 after idempotent call", len(repo.updated))
	}
}

func TestSetBranchActiveEmptyID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		usecase func(*organizationin.BranchPortIn) organizationin.ActivateBranchUseCase
	}{
		{
			name: "activate",
			usecase: func(portIn *organizationin.BranchPortIn) organizationin.ActivateBranchUseCase {
				return portIn.ActivateBranch
			},
		},
		{
			name: "deactivate",
			usecase: func(portIn *organizationin.BranchPortIn) organizationin.ActivateBranchUseCase {
				return portIn.DeactivateBranch
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			portIn, _, transactions, _ := newTestPort(t)
			_, err := tt.usecase(portIn).Execute(testContext(), "")
			if !errors.Is(err, organizationout.ErrBranchNotFound) {
				t.Fatalf("error = %v, want %v", err, organizationout.ErrBranchNotFound)
			}
			if transactions.calls != 0 {
				t.Errorf("transaction calls = %d, want 0", transactions.calls)
			}
		})
	}
}

func TestSetBranchActiveErrors(t *testing.T) {
	t.Parallel()

	t.Run("get error", func(t *testing.T) {
		t.Parallel()

		portIn, repo, _, _ := newTestPort(t)
		repoErr := errors.New("repository failed")
		repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
			return nil, repoErr
		}

		_, err := portIn.DeactivateBranch.Execute(testContext(), testBranchID)
		if !errors.Is(err, repoErr) {
			t.Fatalf("error = %v, want %v", err, repoErr)
		}
	})

	t.Run("update error", func(t *testing.T) {
		t.Parallel()

		portIn, repo, _, _ := newTestPort(t)
		repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
			return branchFixture(t, "Lagos Headquarters", true), nil
		}
		updateErr := errors.New("update failed")
		repo.updateFn = func(context.Context, *branchdomain.Branch) error { return updateErr }

		_, err := portIn.DeactivateBranch.Execute(testContext(), testBranchID)
		if !errors.Is(err, updateErr) {
			t.Fatalf("error = %v, want %v", err, updateErr)
		}
	})
}
