package domain

import (
	"errors"
	"testing"
	"time"
)

// ─── fixtures ─────────────────────────────────────────────────────────────────

const (
	testAssignmentID  = "esa-assignment1"
	testAssignmentID2 = "esa-assignment2"
	testAssignmentID3 = "esa-assignment3"
	testEmployeeID    = "emp-employee1"
	testEmployeeID2   = "emp-employee2"
)

var (
	testEffectiveFrom  = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	testEffectiveUntil = time.Date(2024, 6, 30, 0, 0, 0, 0, time.UTC)
)

// mustAssignment is a test helper that creates an assignment or fails the test.
func mustAssignment(t *testing.T, id, tenantID, employeeID, scheduleID string, from, until time.Time) *EmployeeScheduleAssignment {
	t.Helper()
	a, err := NewEmployeeScheduleAssignment(id, tenantID, employeeID, scheduleID, from, until)
	if err != nil {
		t.Fatalf("mustAssignment(%q): %v", id, err)
	}
	return a
}

// ─── constructor tests ────────────────────────────────────────────────────────

func TestEmployeeScheduleAssignment_ValidAssignment(t *testing.T) {
	a, err := NewEmployeeScheduleAssignment(
		testAssignmentID,
		testScheduleTenant,
		testEmployeeID,
		testScheduleID,
		testEffectiveFrom,
		testEffectiveUntil,
	)
	if err != nil {
		t.Fatalf("NewEmployeeScheduleAssignment() unexpected error = %v", err)
	}
	if a.ID() != testAssignmentID {
		t.Errorf("ID() = %q, want %q", a.ID(), testAssignmentID)
	}
	if a.TenantID() != testScheduleTenant {
		t.Errorf("TenantID() = %q, want %q", a.TenantID(), testScheduleTenant)
	}
	if a.EmployeeID() != testEmployeeID {
		t.Errorf("EmployeeID() = %q, want %q", a.EmployeeID(), testEmployeeID)
	}
	if a.WorkScheduleID() != testScheduleID {
		t.Errorf("WorkScheduleID() = %q, want %q", a.WorkScheduleID(), testScheduleID)
	}
	if !a.EffectiveFrom().Equal(testEffectiveFrom) {
		t.Errorf("EffectiveFrom() = %v, want %v", a.EffectiveFrom(), testEffectiveFrom)
	}
	if !a.EffectiveUntil().Equal(testEffectiveUntil) {
		t.Errorf("EffectiveUntil() = %v, want %v", a.EffectiveUntil(), testEffectiveUntil)
	}
	if a.IsOpenEnded() {
		t.Error("IsOpenEnded() = true, want false")
	}
	if a.CreatedAt().IsZero() || a.UpdatedAt().IsZero() {
		t.Error("timestamps must not be zero")
	}
}

func TestEmployeeScheduleAssignment_InvalidID(t *testing.T) {
	cases := []struct {
		name string
		id   string
	}{
		{"wrong prefix", "sch-assignment1"},
		{"bare prefix only", "esa"},
		{"empty", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewEmployeeScheduleAssignment(tc.id, testScheduleTenant, testEmployeeID, testScheduleID, testEffectiveFrom, time.Time{})
			if !errors.Is(err, ErrInvalidAssignmentID) {
				t.Fatalf("error = %v, want %v", err, ErrInvalidAssignmentID)
			}
		})
	}
}

func TestEmployeeScheduleAssignment_InvalidEmployeeID(t *testing.T) {
	cases := []struct {
		name string
		id   string
	}{
		{"wrong prefix", "obr-someemployee"},
		{"bare prefix", "emp"},
		{"empty", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewEmployeeScheduleAssignment(testAssignmentID, testScheduleTenant, tc.id, testScheduleID, testEffectiveFrom, time.Time{})
			if !errors.Is(err, ErrInvalidEmployeeID) {
				t.Fatalf("error = %v, want %v", err, ErrInvalidEmployeeID)
			}
		})
	}
}

func TestEmployeeScheduleAssignment_InvalidScheduleID(t *testing.T) {
	_, err := NewEmployeeScheduleAssignment(testAssignmentID, testScheduleTenant, testEmployeeID, "bad-id", testEffectiveFrom, time.Time{})
	if !errors.Is(err, ErrInvalidScheduleID) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidScheduleID)
	}
}

func TestEmployeeScheduleAssignment_EmptyTenantID(t *testing.T) {
	_, err := NewEmployeeScheduleAssignment(testAssignmentID, "  ", testEmployeeID, testScheduleID, testEffectiveFrom, time.Time{})
	if !errors.Is(err, ErrTenantIDCannotBeEmpty) {
		t.Fatalf("error = %v, want %v", err, ErrTenantIDCannotBeEmpty)
	}
}

func TestEmployeeScheduleAssignment_MissingEffectiveFrom(t *testing.T) {
	_, err := NewEmployeeScheduleAssignment(testAssignmentID, testScheduleTenant, testEmployeeID, testScheduleID, time.Time{}, time.Time{})
	if !errors.Is(err, ErrEffectiveFromRequired) {
		t.Fatalf("error = %v, want %v", err, ErrEffectiveFromRequired)
	}
}

func TestEmployeeScheduleAssignment_EndDateBeforeStartDate(t *testing.T) {
	until := testEffectiveFrom.AddDate(0, 0, -1) // one day before start
	_, err := NewEmployeeScheduleAssignment(testAssignmentID, testScheduleTenant, testEmployeeID, testScheduleID, testEffectiveFrom, until)
	if !errors.Is(err, ErrEffectiveUntilBeforeFrom) {
		t.Fatalf("error = %v, want %v", err, ErrEffectiveUntilBeforeFrom)
	}
}

func TestEmployeeScheduleAssignment_OpenEndedAssignment(t *testing.T) {
	a, err := NewEmployeeScheduleAssignment(testAssignmentID, testScheduleTenant, testEmployeeID, testScheduleID, testEffectiveFrom, time.Time{})
	if err != nil {
		t.Fatalf("NewEmployeeScheduleAssignment() unexpected error = %v", err)
	}
	if !a.IsOpenEnded() {
		t.Error("IsOpenEnded() = false, want true")
	}
	if !a.EffectiveUntil().IsZero() {
		t.Errorf("EffectiveUntil() = %v, want zero", a.EffectiveUntil())
	}
}

// ─── reconstitution test ──────────────────────────────────────────────────────

func TestEmployeeScheduleAssignment_ValidHistoricalAssignments(t *testing.T) {
	now := time.Now().UTC()
	past := now.AddDate(-1, 0, 0)

	// A closed historical assignment with explicit timestamps.
	historical, err := ReconstituteEmployeeScheduleAssignment(
		testAssignmentID,
		testScheduleTenant,
		testEmployeeID,
		testScheduleID,
		past,
		now.AddDate(0, -6, 0),
		past.AddDate(0, 0, -1),
		past,
	)
	if err != nil {
		t.Fatalf("ReconstituteEmployeeScheduleAssignment() unexpected error = %v", err)
	}
	if historical.IsOpenEnded() {
		t.Error("historical assignment must not be open-ended")
	}
	if historical.CreatedAt().Location() != time.UTC {
		t.Error("createdAt must be in UTC")
	}

	// An open-ended assignment can also be reconstituted.
	openEnded, err := ReconstituteEmployeeScheduleAssignment(
		testAssignmentID2,
		testScheduleTenant,
		testEmployeeID,
		testScheduleID,
		now,
		time.Time{},
		now,
		now,
	)
	if err != nil {
		t.Fatalf("ReconstituteEmployeeScheduleAssignment() open-ended unexpected error = %v", err)
	}
	if !openEnded.IsOpenEnded() {
		t.Error("reconstituted assignment must be open-ended")
	}
}

// ─── overlap detection ────────────────────────────────────────────────────────

func TestEmployeeScheduleAssignment_OverlapDetection(t *testing.T) {
	jan := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	mar := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	may := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	jul := time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC)
	sep := time.Date(2024, 9, 1, 0, 0, 0, 0, time.UTC)

	// Jan–Apr assignment.
	a1 := mustAssignment(t, testAssignmentID, testScheduleTenant, testEmployeeID, testScheduleID, jan, may)
	// Mar–Jun assignment — overlaps with a1.
	a2 := mustAssignment(t, testAssignmentID2, testScheduleTenant, testEmployeeID, testScheduleID, mar, jul)
	// Jul–Sep assignment — does not overlap with a1.
	a3 := mustAssignment(t, testAssignmentID3, testScheduleTenant, testEmployeeID, testScheduleID, jul, sep)
	// Open-ended from Mar — overlaps with a1 and a3.
	aOpen := mustAssignment(t, "esa-open", testScheduleTenant, testEmployeeID, testScheduleID, mar, time.Time{})

	tests := []struct {
		name    string
		x, y    *EmployeeScheduleAssignment
		wantOvl bool
	}{
		{"same period overlaps with itself", a1, a1, true},
		{"partial overlap", a1, a2, true},
		{"adjacent non-overlapping", a1, a3, false},
		{"open-ended overlaps earlier closed", aOpen, a1, true},
		{"open-ended overlaps later closed", aOpen, a3, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.x.OverlapsWith(tc.y)
			if got != tc.wantOvl {
				t.Errorf("OverlapsWith() = %v, want %v", got, tc.wantOvl)
			}
			// symmetry
			got2 := tc.y.OverlapsWith(tc.x)
			if got2 != tc.wantOvl {
				t.Errorf("OverlapsWith() symmetric = %v, want %v", got2, tc.wantOvl)
			}
		})
	}
}

// ─── Close mutation ───────────────────────────────────────────────────────────

func TestEmployeeScheduleAssignment_Close(t *testing.T) {
	a := mustAssignment(t, testAssignmentID, testScheduleTenant, testEmployeeID, testScheduleID, testEffectiveFrom, time.Time{})
	if !a.IsOpenEnded() {
		t.Fatal("expected open-ended assignment before Close()")
	}

	// Closing with a zero date is rejected.
	if err := a.Close(time.Time{}); !errors.Is(err, ErrEffectiveFromRequired) {
		t.Fatalf("Close() with zero date error = %v, want %v", err, ErrEffectiveFromRequired)
	}

	// Closing with a date before start is rejected.
	if err := a.Close(testEffectiveFrom.AddDate(0, 0, -1)); !errors.Is(err, ErrEffectiveUntilBeforeFrom) {
		t.Fatalf("Close() with past date error = %v, want %v", err, ErrEffectiveUntilBeforeFrom)
	}

	// Valid close.
	closeDate := testEffectiveFrom.AddDate(0, 6, 0)
	if err := a.Close(closeDate); err != nil {
		t.Fatalf("Close() unexpected error = %v", err)
	}
	if a.IsOpenEnded() {
		t.Error("IsOpenEnded() = true after Close()")
	}
	if !a.EffectiveUntil().Equal(closeDate) {
		t.Errorf("EffectiveUntil() = %v, want %v", a.EffectiveUntil(), closeDate)
	}
}

func TestReconstituteEmployeeScheduleAssignment_Validation(t *testing.T) {
	createdAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	updatedAt := createdAt

	if _, err := ReconstituteEmployeeScheduleAssignment("bad", testScheduleTenant, testEmployeeID, testScheduleID, testEffectiveFrom, time.Time{}, createdAt, updatedAt); !errors.Is(err, ErrInvalidAssignmentID) {
		t.Fatalf("invalid id error = %v, want %v", err, ErrInvalidAssignmentID)
	}
	if _, err := ReconstituteEmployeeScheduleAssignment(testAssignmentID, testScheduleTenant, testEmployeeID, testScheduleID, time.Time{}, time.Time{}, createdAt, updatedAt); !errors.Is(err, ErrEffectiveFromRequired) {
		t.Fatalf("zero effectiveFrom error = %v, want %v", err, ErrEffectiveFromRequired)
	}
	if _, err := ReconstituteEmployeeScheduleAssignment(testAssignmentID, testScheduleTenant, testEmployeeID, testScheduleID, testEffectiveFrom, testEffectiveFrom.AddDate(0, 0, -1), createdAt, updatedAt); !errors.Is(err, ErrEffectiveUntilBeforeFrom) {
		t.Fatalf("effectiveUntil before effectiveFrom error = %v, want %v", err, ErrEffectiveUntilBeforeFrom)
	}
}
