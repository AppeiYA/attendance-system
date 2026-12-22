package branchusecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	branchdomain "github.com/AppeiYA/attendance-system/internal/organization/domain/branches"
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	tenantctx "github.com/AppeiYA/attendance-system/internal/shared/tenant"
)

const (
	testTenantID = "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b"
	testBranchID = "obr-1"
)

type stubBranchRepository struct {
	organizationout.BranchRepository

	getByIDFn   func(ctx context.Context, id string) (*branchdomain.Branch, error)
	getByNameFn func(ctx context.Context, name string) (*branchdomain.Branch, error)
	listFn      func(ctx context.Context, limit, offset int) ([]*branchdomain.Branch, error)
	countFn     func(ctx context.Context) (int, error)
	saveFn      func(ctx context.Context, branch *branchdomain.Branch) error
	updateFn    func(ctx context.Context, branch *branchdomain.Branch) error

	saved         []*branchdomain.Branch
	updated       []*branchdomain.Branch
	listLimit     int
	listOffset    int
	listCallCount int
}

func (r *stubBranchRepository) GetBranchByID(
	ctx context.Context,
	id string,
) (*branchdomain.Branch, error) {
	if r.getByIDFn != nil {
		return r.getByIDFn(ctx, id)
	}
	return nil, organizationout.ErrBranchNotFound
}

func (r *stubBranchRepository) GetBranchByName(
	ctx context.Context,
	name string,
) (*branchdomain.Branch, error) {
	if r.getByNameFn != nil {
		return r.getByNameFn(ctx, name)
	}
	return nil, organizationout.ErrBranchNotFound
}

func (r *stubBranchRepository) ListBranches(
	ctx context.Context,
	limit, offset int,
) ([]*branchdomain.Branch, error) {
	r.listLimit = limit
	r.listOffset = offset
	r.listCallCount++
	if r.listFn != nil {
		return r.listFn(ctx, limit, offset)
	}
	return nil, nil
}

func (r *stubBranchRepository) CountBranches(ctx context.Context) (int, error) {
	if r.countFn != nil {
		return r.countFn(ctx)
	}
	return 0, nil
}

func (r *stubBranchRepository) SaveBranch(
	ctx context.Context,
	branch *branchdomain.Branch,
) error {
	if r.saveFn != nil {
		if err := r.saveFn(ctx, branch); err != nil {
			return err
		}
	}
	r.saved = append(r.saved, branch)
	return nil
}

func (r *stubBranchRepository) UpdateBranch(
	ctx context.Context,
	branch *branchdomain.Branch,
) error {
	if r.updateFn != nil {
		if err := r.updateFn(ctx, branch); err != nil {
			return err
		}
	}
	r.updated = append(r.updated, branch)
	return nil
}

type stubTransactions struct {
	organizationout.TransactionManager
	withinFn func(ctx context.Context, fn func(context.Context) error) error
	calls    int
}

func (t *stubTransactions) WithinTransaction(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	t.calls++
	if t.withinFn != nil {
		return t.withinFn(ctx, fn)
	}
	return fn(ctx)
}

type stubIDGenerator struct {
	organizationout.IDGenerator
	id       string
	err      error
	prefixes []string
}

func (g *stubIDGenerator) GenerateID(prefix string) (string, error) {
	g.prefixes = append(g.prefixes, prefix)
	if g.err != nil {
		return "", g.err
	}
	if g.id != "" {
		return g.id, nil
	}
	return prefix + "-generated", nil
}

func newTestPort(
	t *testing.T,
) (*organizationin.BranchPortIn, *stubBranchRepository, *stubTransactions, *stubIDGenerator) {
	t.Helper()

	repo := &stubBranchRepository{}
	transactions := &stubTransactions{}
	ids := &stubIDGenerator{id: "obr-generated"}

	portIn, err := New(Dependencies{
		Branches:     repo,
		Transactions: transactions,
		IDs:          ids,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return portIn, repo, transactions, ids
}

func testContext() context.Context {
	return tenantctx.WithTenant(context.Background(), uuid.MustParse(testTenantID))
}

func branchFixture(t *testing.T, name string, isActive bool) *branchdomain.Branch {
	t.Helper()
	return branchFixtureWithID(t, testBranchID, name, isActive)
}

func branchFixtureWithID(
	t *testing.T,
	id, name string,
	isActive bool,
) *branchdomain.Branch {
	t.Helper()

	createdAt := time.Date(2025, time.March, 1, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	branch, err := branchdomain.ReconstituteBranch(
		id,
		testTenantID,
		name,
		"Lagos",
		"Lagos",
		"NG",
		"1 Marina Road",
		"Victoria Island",
		6.4550575,
		3.3845612,
		100,
		string(branchdomain.GeofenceModeStrict),
		"Africa/Lagos",
		isActive,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("ReconstituteBranch: %v", err)
	}
	return branch
}

func validCreateRequest() organizationin.CreateBranchRequest {
	return organizationin.CreateBranchRequest{
		Name:           "Lagos Headquarters",
		City:           "Lagos",
		State:          "Lagos",
		CountryCode:    "NG",
		AddressLine1:   "1 Marina Road",
		AddressLine2:   "Victoria Island",
		Latitude:       6.4550575,
		Longitude:      3.3845612,
		GeofenceRadius: 100,
		GeofenceMode:   string(branchdomain.GeofenceModeStrict),
		Timezone:       "Africa/Lagos",
	}
}

func validUpdateRequest(name string, isActive bool) organizationin.UpdateBranchRequest {
	return organizationin.UpdateBranchRequest{
		Name:           name,
		City:           "Lagos",
		State:          "Lagos",
		CountryCode:    "NG",
		AddressLine1:   "1 Marina Road",
		AddressLine2:   "Victoria Island",
		Latitude:       6.4550575,
		Longitude:      3.3845612,
		GeofenceRadius: 100,
		GeofenceMode:   string(branchdomain.GeofenceModeStrict),
		Timezone:       "Africa/Lagos",
		IsActive:       isActive,
	}
}
