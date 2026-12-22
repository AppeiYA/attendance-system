package branchusecase

import "testing"

func TestNewRequiresDependencies(t *testing.T) {
	t.Parallel()

	repo := &stubBranchRepository{}
	transactions := &stubTransactions{}
	ids := &stubIDGenerator{id: testBranchID}

	tests := []struct {
		name string
		deps Dependencies
	}{
		{name: "missing branch repository", deps: Dependencies{Transactions: transactions, IDs: ids}},
		{name: "missing transaction manager", deps: Dependencies{Branches: repo, IDs: ids}},
		{name: "missing id generator", deps: Dependencies{Branches: repo, Transactions: transactions}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := New(tt.deps); err == nil {
				t.Fatal("New() error = nil, want dependency error")
			}
		})
	}
}
