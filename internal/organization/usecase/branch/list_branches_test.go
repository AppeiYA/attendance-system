package branchusecase

import (
	"context"
	"errors"
	"testing"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
)

func TestListBranchesSuccess(t *testing.T) {
	t.Parallel()

	portIn, repo, transactions, _ := newTestPort(t)
	first := branchFixture(t, "Lagos Headquarters", true)
	second := branchFixture(t, "Abuja Office", false)
	repo.listFn = func(context.Context, int, int) ([]*branchdomain.Branch, error) {
		return []*branchdomain.Branch{first, nil, second}, nil
	}
	repo.countFn = func(context.Context) (int, error) {
		return 3, nil
	}

	response, err := portIn.ListBranches.Execute(testContext(), organizationin.ListBranchesRequest{})
	if err != nil {
		t.Fatalf("ListBranches.Execute() unexpected error = %v", err)
	}

	if len(response.Branches) != 2 {
		t.Fatalf("branches = %d, want 2", len(response.Branches))
	}
	if response.Total != 3 {
		t.Errorf("total = %d, want 3", response.Total)
	}
	if response.Branches[0].Name != "Lagos Headquarters" ||
		response.Branches[1].Name != "Abuja Office" {
		t.Errorf("branch names = %q/%q", response.Branches[0].Name, response.Branches[1].Name)
	}
	if response.Branches[0].IsActive == response.Branches[1].IsActive {
		t.Error("branch active flags should differ")
	}
	if transactions.calls != 1 {
		t.Errorf("transaction calls = %d, want 1", transactions.calls)
	}
}

func TestListBranchesPassesNormalizedPagination(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repo.listFn = func(context.Context, int, int) ([]*branchdomain.Branch, error) {
		return []*branchdomain.Branch{}, nil
	}

	_, err := portIn.ListBranches.Execute(testContext(), organizationin.ListBranchesRequest{
		Limit:  -10,
		Offset: -1,
	})
	if err != nil {
		t.Fatalf("ListBranches.Execute() unexpected error = %v", err)
	}
	if repo.listLimit != organizationin.ListBranchesDefaultLimit || repo.listOffset != 0 {
		t.Fatalf("repo got limit=%d offset=%d, want %d/0",
			repo.listLimit, repo.listOffset, organizationin.ListBranchesDefaultLimit)
	}

	_, err = portIn.ListBranches.Execute(testContext(), organizationin.ListBranchesRequest{
		Limit:  organizationin.ListBranchesMaxLimit + 1,
		Offset: 20,
	})
	if err != nil {
		t.Fatalf("ListBranches.Execute() unexpected error = %v", err)
	}
	if repo.listLimit != organizationin.ListBranchesMaxLimit || repo.listOffset != 20 {
		t.Fatalf("repo got limit=%d offset=%d, want %d/20",
			repo.listLimit, repo.listOffset, organizationin.ListBranchesMaxLimit)
	}
}

func TestListBranchesEmpty(t *testing.T) {
	t.Parallel()

	portIn, _, _, _ := newTestPort(t)

	response, err := portIn.ListBranches.Execute(testContext(), organizationin.ListBranchesRequest{})
	if err != nil {
		t.Fatalf("ListBranches.Execute() unexpected error = %v", err)
	}
	if response.Branches == nil {
		t.Error("Branches = nil, want empty slice")
	}
	if len(response.Branches) != 0 {
		t.Errorf("branches = %d, want 0", len(response.Branches))
	}
}

func TestListBranchesCountError(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	countErr := errors.New("count failed")
	repo.countFn = func(context.Context) (int, error) {
		return 0, countErr
	}

	_, err := portIn.ListBranches.Execute(testContext(), organizationin.ListBranchesRequest{})
	if !errors.Is(err, countErr) {
		t.Fatalf("error = %v, want %v", err, countErr)
	}
	if repo.listCallCount != 0 {
		t.Errorf("ListBranches calls = %d, want 0 when count fails", repo.listCallCount)
	}
}

func TestListBranchesRepositoryError(t *testing.T) {
	t.Parallel()

	portIn, repo, _, _ := newTestPort(t)
	repoErr := errors.New("repository failed")
	repo.listFn = func(context.Context, int, int) ([]*branchdomain.Branch, error) {
		return nil, repoErr
	}

	_, err := portIn.ListBranches.Execute(testContext(), organizationin.ListBranchesRequest{})
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want %v", err, repoErr)
	}
}

func TestListBranchesTransactionError(t *testing.T) {
	t.Parallel()

	portIn, _, transactions, _ := newTestPort(t)
	txErr := errors.New("transaction failed")
	transactions.withinFn = func(context.Context, func(context.Context) error) error {
		return txErr
	}

	_, err := portIn.ListBranches.Execute(testContext(), organizationin.ListBranchesRequest{})
	if !errors.Is(err, txErr) {
		t.Fatalf("error = %v, want %v", err, txErr)
	}
}
