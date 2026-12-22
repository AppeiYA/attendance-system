package branchusecase

import (
	"context"
	"errors"
	"testing"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
)

func TestGetBranchSuccess(t *testing.T) {
	t.Parallel()

	portIn, repo, transactions, _ := newTestPort(t)
	expected := branchFixture(t, "Lagos Headquarters", true)
	repo.getByIDFn = func(_ context.Context, id string) (*branchdomain.Branch, error) {
		if id != testBranchID {
			t.Fatalf("GetBranchByID() id = %q, want %q", id, testBranchID)
		}
		return expected, nil
	}

	response, err := portIn.GetBranch.Execute(testContext(), testBranchID)
	if err != nil {
		t.Fatalf("GetBranch.Execute() unexpected error = %v", err)
	}

	if response.ID != expected.ID() || response.Name != expected.Name().Value() {
		t.Errorf("response = %q/%q, want %q/%q",
			response.ID, response.Name, expected.ID(), expected.Name().Value())
	}
	if response.GeofenceMode != expected.GeofenceMode().String() {
		t.Errorf("GeofenceMode = %q, want %q", response.GeofenceMode, expected.GeofenceMode())
	}
	if !response.IsActive {
		t.Error("IsActive = false, want true")
	}
	if transactions.calls != 1 {
		t.Errorf("transaction calls = %d, want 1", transactions.calls)
	}
}

func TestGetBranchEmptyID(t *testing.T) {
	t.Parallel()

	portIn, _, transactions, _ := newTestPort(t)

	_, err := portIn.GetBranch.Execute(testContext(), "")
	if !errors.Is(err, organizationout.ErrBranchNotFound) {
		t.Fatalf("error = %v, want %v", err, organizationout.ErrBranchNotFound)
	}
	if transactions.calls != 0 {
		t.Errorf("transaction calls = %d, want 0", transactions.calls)
	}
}

func TestGetBranchRepositoryError(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repoErr := errors.New("repository failed")
	repo.getByIDFn = func(context.Context, string) (*branchdomain.Branch, error) {
		return nil, repoErr
	}

	_, err := portIn.GetBranch.Execute(testContext(), testBranchID)
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want %v", err, repoErr)
	}
}
