package domain

import (
	"errors"
	"testing"
	"time"
)

// ─── fixtures ─────────────────────────────────────────────────────────────────

const (
	testShiftInstanceID  = "shi-instance1"
	testShiftInstanceID2 = "shi-instance2"
	testShiftInstanceID3 = "shi-instance3"
	testBranchID         = "obr-branch001"
)

// mustShiftInstance is a test helper that creates a shift instance or fails the test.
func mustShiftInstance(t *testing.T, id string, startsAt, endsAt time.Time) *ShiftInstance {
	t.Helper()
	si, err := NewShiftInstance(
		id,
		testScheduleTenant,
		testScheduleID,
		testShiftDefID,
		testEmployeeID,
		testBranchID,
		startsAt,
		endsAt,
	)
	if err != nil {
		t.Fatalf("mustShiftInstance(%q): %v", id, err)
	}
	return si
}

// ─── valid cases ──────────────────────────────────────────────────────────────

func TestShiftInstance_ValidDaytimeShift(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)

	si, err := NewShiftInstance(
		testShiftInstanceID,
		testScheduleTenant,
		testScheduleID,
		testShiftDefID,
		testEmployeeID,
		testBranchID,
		startsAt,
		endsAt,
	)
	if err != nil {
		t.Fatalf("NewShiftInstance() unexpected error = %v", err)
	}
	if si.ID() != testShiftInstanceID {
		t.Errorf("ID() = %q, want %q", si.ID(), testShiftInstanceID)
	}
	if si.TenantID() != testScheduleTenant {
		t.Errorf("TenantID() = %q, want %q", si.TenantID(), testScheduleTenant)
	}
	if si.WorkScheduleID() != testScheduleID {
		t.Errorf("WorkScheduleID() = %q, want %q", si.WorkScheduleID(), testScheduleID)
	}
	if si.ShiftDefinitionID() != testShiftDefID {
		t.Errorf("ShiftDefinitionID() = %q, want %q", si.ShiftDefinitionID(), testShiftDefID)
	}
	if si.EmployeeID() != testEmployeeID {
		t.Errorf("EmployeeID() = %q, want %q", si.EmployeeID(), testEmployeeID)
	}
	if si.BranchID() != testBranchID {
		t.Errorf("BranchID() = %q, want %q", si.BranchID(), testBranchID)
	}
	if !si.StartsAt().Equal(startsAt) {
		t.Errorf("StartsAt() = %v, want %v", si.StartsAt(), startsAt)
	}
	if !si.EndsAt().Equal(endsAt) {
		t.Errorf("EndsAt() = %v, want %v", si.EndsAt(), endsAt)
	}
	if si.Duration() != 8*time.Hour {
		t.Errorf("Duration() = %v, want 8h", si.Duration())
	}
	if si.IsOvernight() {
		t.Error("IsOvernight() = true, want false for a same-day shift")
	}
	if si.CreatedAt().IsZero() || si.UpdatedAt().IsZero() {
		t.Error("timestamps must not be zero")
	}
}

func TestShiftInstance_ValidOvernightShift(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 22, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 16, 6, 0, 0, 0, time.UTC)

	si, err := NewShiftInstance(
		testShiftInstanceID,
		testScheduleTenant,
		testScheduleID,
		testShiftDefID,
		testEmployeeID,
		testBranchID,
		startsAt,
		endsAt,
	)
	if err != nil {
		t.Fatalf("NewShiftInstance() unexpected error = %v", err)
	}
	if si.Duration() != 8*time.Hour {
		t.Errorf("Duration() = %v, want 8h", si.Duration())
	}
	if !si.IsOvernight() {
		t.Error("IsOvernight() = false, want true for a cross-midnight shift")
	}
}

// ─── identifier validation ────────────────────────────────────────────────────

func TestShiftInstance_InvalidID(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)

	cases := []struct {
		name string
		id   string
	}{
		{"wrong prefix", "esa-instance1"},
		{"bare prefix", "shi"},
		{"empty", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewShiftInstance(tc.id, testScheduleTenant, testScheduleID, testShiftDefID, testEmployeeID, testBranchID, startsAt, endsAt)
			if !errors.Is(err, ErrInvalidShiftInstanceID) {
				t.Fatalf("error = %v, want %v", err, ErrInvalidShiftInstanceID)
			}
		})
	}
}

func TestShiftInstance_InvalidScheduleID(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, testScheduleTenant, "bad-id", testShiftDefID, testEmployeeID, testBranchID, startsAt, endsAt)
	if !errors.Is(err, ErrInvalidScheduleID) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidScheduleID)
	}
}

func TestShiftInstance_InvalidShiftDefinitionID(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, testScheduleTenant, testScheduleID, "sch-wrongprefix", testEmployeeID, testBranchID, startsAt, endsAt)
	if !errors.Is(err, ErrInvalidShiftDefinitionID) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidShiftDefinitionID)
	}
}

func TestShiftInstance_InvalidEmployeeID(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, testScheduleTenant, testScheduleID, testShiftDefID, "bad-employee", testBranchID, startsAt, endsAt)
	if !errors.Is(err, ErrInvalidEmployeeID) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidEmployeeID)
	}
}

func TestShiftInstance_InvalidBranchID(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, testScheduleTenant, testScheduleID, testShiftDefID, testEmployeeID, "bad-branch", startsAt, endsAt)
	if !errors.Is(err, ErrInvalidBranchID) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidBranchID)
	}
}

func TestShiftInstance_EmptyTenantID(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, "  ", testScheduleID, testShiftDefID, testEmployeeID, testBranchID, startsAt, endsAt)
	if !errors.Is(err, ErrTenantIDCannotBeEmpty) {
		t.Fatalf("error = %v, want %v", err, ErrTenantIDCannotBeEmpty)
	}
}

// ─── timestamp validation ─────────────────────────────────────────────────────

func TestShiftInstance_MissingStartsAt(t *testing.T) {
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, testScheduleTenant, testScheduleID, testShiftDefID, testEmployeeID, testBranchID, time.Time{}, endsAt)
	if !errors.Is(err, ErrStartsAtRequired) {
		t.Fatalf("error = %v, want %v", err, ErrStartsAtRequired)
	}
}

func TestShiftInstance_MissingEndsAt(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, testScheduleTenant, testScheduleID, testShiftDefID, testEmployeeID, testBranchID, startsAt, time.Time{})
	if !errors.Is(err, ErrEndsAtRequired) {
		t.Fatalf("error = %v, want %v", err, ErrEndsAtRequired)
	}
}

func TestShiftInstance_EndsAtEqualToStartsAt(t *testing.T) {
	ts := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, testScheduleTenant, testScheduleID, testShiftDefID, testEmployeeID, testBranchID, ts, ts)
	if !errors.Is(err, ErrEndsAtNotAfterStartsAt) {
		t.Fatalf("error = %v, want %v", err, ErrEndsAtNotAfterStartsAt)
	}
}

func TestShiftInstance_EndsAtBeforeStartsAt(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	_, err := NewShiftInstance(testShiftInstanceID, testScheduleTenant, testScheduleID, testShiftDefID, testEmployeeID, testBranchID, startsAt, endsAt)
	if !errors.Is(err, ErrEndsAtNotAfterStartsAt) {
		t.Fatalf("error = %v, want %v", err, ErrEndsAtNotAfterStartsAt)
	}
}

// ─── UTC handling ─────────────────────────────────────────────────────────────

func TestShiftInstance_UTCTimestampHandling(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Bangkok") // UTC+7
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	// 09:00 Bangkok local = 02:00 UTC
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, loc)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, loc)

	si, err := NewShiftInstance(
		testShiftInstanceID,
		testScheduleTenant,
		testScheduleID,
		testShiftDefID,
		testEmployeeID,
		testBranchID,
		startsAt,
		endsAt,
	)
	if err != nil {
		t.Fatalf("NewShiftInstance() unexpected error = %v", err)
	}
	if si.StartsAt().Location() != time.UTC {
		t.Errorf("StartsAt() location = %v, want UTC", si.StartsAt().Location())
	}
	if si.EndsAt().Location() != time.UTC {
		t.Errorf("EndsAt() location = %v, want UTC", si.EndsAt().Location())
	}
	wantStart := time.Date(2024, 3, 15, 2, 0, 0, 0, time.UTC)
	if !si.StartsAt().Equal(wantStart) {
		t.Errorf("StartsAt() = %v, want %v", si.StartsAt(), wantStart)
	}
}

// ─── multiple instances per employee per day ──────────────────────────────────

func TestShiftInstance_MultipleInstancesSameEmployeeSameDay(t *testing.T) {
	day := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)

	// Morning instance.
	si1 := mustShiftInstance(t, testShiftInstanceID, day.Add(6*time.Hour), day.Add(14*time.Hour))
	// Afternoon instance on the same calendar day.
	si2 := mustShiftInstance(t, testShiftInstanceID2, day.Add(14*time.Hour+30*time.Minute), day.Add(22*time.Hour+30*time.Minute))

	if si1.EmployeeID() != si2.EmployeeID() {
		t.Fatal("both instances must share the same employee ID")
	}
	startDay1 := si1.StartsAt().Truncate(24 * time.Hour)
	startDay2 := si2.StartsAt().Truncate(24 * time.Hour)
	if !startDay1.Equal(startDay2) {
		t.Errorf("both instances must fall on the same calendar day: %v vs %v", startDay1, startDay2)
	}
	if si1.Duration() != 8*time.Hour || si2.Duration() != 8*time.Hour {
		t.Errorf("unexpected durations: %v, %v", si1.Duration(), si2.Duration())
	}
}

// ─── reconstitution ───────────────────────────────────────────────────────────

func TestShiftInstance_Reconstitution(t *testing.T) {
	startsAt := time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)
	endsAt := time.Date(2024, 3, 15, 17, 0, 0, 0, time.UTC)
	createdAt := time.Date(2024, 3, 14, 10, 0, 0, 0, time.UTC)
	updatedAt := createdAt

	si, err := ReconstituteShiftInstance(
		testShiftInstanceID,
		testScheduleTenant,
		testScheduleID,
		testShiftDefID,
		testEmployeeID,
		testBranchID,
		startsAt,
		endsAt,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("ReconstituteShiftInstance() unexpected error = %v", err)
	}
	if !si.CreatedAt().Equal(createdAt) {
		t.Errorf("CreatedAt() = %v, want %v", si.CreatedAt(), createdAt)
	}
	if si.StartsAt().Location() != time.UTC {
		t.Errorf("StartsAt() not in UTC: %v", si.StartsAt().Location())
	}

	// Reconstitution with a nil-equivalent branchID (empty string is allowed).
	_, err = ReconstituteShiftInstance(
		testShiftInstanceID,
		testScheduleTenant,
		testScheduleID,
		testShiftDefID,
		testEmployeeID,
		"", // branch is optional at the domain level
		startsAt,
		endsAt,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("ReconstituteShiftInstance() with empty branchID unexpected error = %v", err)
	}

	// Invalid reconstitution cases.
	if _, err := ReconstituteShiftInstance("bad", testScheduleTenant, testScheduleID, testShiftDefID, testEmployeeID, "", startsAt, endsAt, createdAt, updatedAt); !errors.Is(err, ErrInvalidShiftInstanceID) {
		t.Fatalf("invalid id error = %v, want %v", err, ErrInvalidShiftInstanceID)
	}
	if _, err := ReconstituteShiftInstance(testShiftInstanceID, testScheduleTenant, testScheduleID, testShiftDefID, testEmployeeID, "", endsAt, startsAt, createdAt, updatedAt); !errors.Is(err, ErrEndsAtNotAfterStartsAt) {
		t.Fatalf("endsAt before startsAt error = %v, want %v", err, ErrEndsAtNotAfterStartsAt)
	}
}
