package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestScheduleName(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{name: "valid name", value: "Standard Week", want: "Standard Week"},
		{name: "trimmed", value: "  Night Crew  ", want: "Night Crew"},
		{name: "max length", value: strings.Repeat("a", 100), want: strings.Repeat("a", 100)},
		{name: "empty", value: "", wantErr: ErrScheduleNameEmpty},
		{name: "whitespace only", value: " \t ", wantErr: ErrScheduleNameEmpty},
		{name: "too long", value: strings.Repeat("a", 101), wantErr: ErrScheduleNameTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewScheduleName(tt.value)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewScheduleName() error = %v, want %v", err, tt.wantErr)
				}
				if got != nil {
					t.Fatalf("NewScheduleName() = %v, want nil", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewScheduleName() unexpected error = %v", err)
			}
			if got.Value() != tt.want {
				t.Errorf("Value() = %q, want %q", got.Value(), tt.want)
			}
			if got.IsZero() {
				t.Error("IsZero() = true, want false")
			}
		})
	}

	var nilName *ScheduleName
	if nilName.Value() != "" || !nilName.IsZero() {
		t.Error("nil ScheduleName must return empty value and IsZero=true")
	}
}

func TestScheduleDescription(t *testing.T) {
	valid, err := NewScheduleDescription("  Regular Mon-Fri shift  ")
	if err != nil {
		t.Fatalf("NewScheduleDescription() unexpected error = %v", err)
	}
	if valid.Value() != "Regular Mon-Fri shift" || valid.IsZero() {
		t.Fatalf("unexpected description: value=%q isZero=%v", valid.Value(), valid.IsZero())
	}

	empty, err := NewScheduleDescription("   ")
	if err != nil {
		t.Fatalf("NewScheduleDescription(blank) unexpected error = %v", err)
	}
	if !empty.IsZero() || empty.Value() != "" {
		t.Error("blank description should have IsZero=true and empty Value")
	}

	if _, err := NewScheduleDescription(strings.Repeat("a", 501)); !errors.Is(err, ErrScheduleDescriptionTooLong) {
		t.Fatalf("NewScheduleDescription(too long) error = %v, want %v", err, ErrScheduleDescriptionTooLong)
	}

	var nilDesc *ScheduleDescription
	if nilDesc.Value() != "" || !nilDesc.IsZero() {
		t.Error("nil ScheduleDescription must return empty value and IsZero=true")
	}
}

func TestNewSchedule(t *testing.T) {
	name, _ := NewScheduleName("Standard Schedule")
	desc, _ := NewScheduleDescription("Weekday office schedule")
	before := time.Now().UTC()

	sch, err := NewSchedule(testScheduleID, testScheduleTenant, name, desc, true)
	if err != nil {
		t.Fatalf("NewSchedule() unexpected error = %v", err)
	}
	after := time.Now().UTC()

	if sch.ID() != testScheduleID {
		t.Errorf("ID() = %q, want %q", sch.ID(), testScheduleID)
	}
	if sch.TenantID() != testScheduleTenant {
		t.Errorf("TenantID() = %q, want %q", sch.TenantID(), testScheduleTenant)
	}
	if sch.Name().Value() != "Standard Schedule" {
		t.Errorf("Name() = %q, want %q", sch.Name().Value(), "Standard Schedule")
	}
	if sch.Description().Value() != "Weekday office schedule" {
		t.Errorf("Description() = %q, want %q", sch.Description().Value(), "Weekday office schedule")
	}
	if !sch.IsDefault() {
		t.Error("IsDefault() = false, want true")
	}
	if sch.CreatedAt().Before(before) || sch.CreatedAt().After(after) {
		t.Errorf("CreatedAt() = %v, want between %v and %v", sch.CreatedAt(), before, after)
	}
	if !sch.CreatedAt().Equal(sch.UpdatedAt()) {
		t.Error("CreatedAt() and UpdatedAt() must match on creation")
	}

	// Zero description normalizes to nil.
	emptyDesc, _ := NewScheduleDescription("")
	schNoDesc, err := NewSchedule(testScheduleID, testScheduleTenant, name, emptyDesc, false)
	if err != nil {
		t.Fatalf("NewSchedule(emptyDesc) unexpected error = %v", err)
	}
	if schNoDesc.Description() != nil {
		t.Error("zero description should be normalized to nil")
	}
}

func TestNewScheduleValidation(t *testing.T) {
	name, _ := NewScheduleName("Valid")

	if _, err := NewSchedule("", testScheduleTenant, name, nil, false); !errors.Is(err, ErrInvalidScheduleID) {
		t.Fatalf("empty id error = %v, want %v", err, ErrInvalidScheduleID)
	}
	if _, err := NewSchedule("bad-1", testScheduleTenant, name, nil, false); !errors.Is(err, ErrInvalidScheduleID) {
		t.Fatalf("wrong prefix error = %v, want %v", err, ErrInvalidScheduleID)
	}
	if _, err := NewSchedule("sch", testScheduleTenant, name, nil, false); !errors.Is(err, ErrInvalidScheduleID) {
		t.Fatalf("bare prefix error = %v, want %v", err, ErrInvalidScheduleID)
	}
	if _, err := NewSchedule(testScheduleID, " ", name, nil, false); !errors.Is(err, ErrTenantIDCannotBeEmpty) {
		t.Fatalf("empty tenant error = %v, want %v", err, ErrTenantIDCannotBeEmpty)
	}
	if _, err := NewSchedule(testScheduleID, testScheduleTenant, nil, nil, false); !errors.Is(err, ErrScheduleNameRequired) {
		t.Fatalf("nil name error = %v, want %v", err, ErrScheduleNameRequired)
	}
	if _, err := NewSchedule(testScheduleID, testScheduleTenant, &ScheduleName{}, nil, false); !errors.Is(err, ErrScheduleNameRequired) {
		t.Fatalf("zero name error = %v, want %v", err, ErrScheduleNameRequired)
	}
}

func TestReconstituteSchedule(t *testing.T) {
	createdAt := time.Date(2025, time.March, 1, 8, 0, 0, 0, time.FixedZone("WAT", 3600))
	updatedAt := createdAt.Add(time.Hour)

	sch, err := ReconstituteSchedule(
		testScheduleID,
		testScheduleTenant,
		"Standard Schedule",
		"Core hours",
		true,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("ReconstituteSchedule() unexpected error = %v", err)
	}
	if sch.Name().Value() != "Standard Schedule" || sch.Description().Value() != "Core hours" || !sch.IsDefault() {
		t.Fatalf("unexpected reconstituted schedule: %+v", sch)
	}
	if !sch.CreatedAt().Equal(createdAt) || sch.CreatedAt().Location() != time.UTC {
		t.Errorf("CreatedAt() = %v, want %v UTC", sch.CreatedAt(), createdAt.UTC())
	}
	if !sch.UpdatedAt().Equal(updatedAt) || sch.UpdatedAt().Location() != time.UTC {
		t.Errorf("UpdatedAt() = %v, want %v UTC", sch.UpdatedAt(), updatedAt.UTC())
	}

	// Empty description stays nil.
	schNoDesc, err := ReconstituteSchedule(testScheduleID, testScheduleTenant, "No Desc", "", false, createdAt, updatedAt)
	if err != nil {
		t.Fatalf("ReconstituteSchedule(empty desc) unexpected error = %v", err)
	}
	if schNoDesc.Description() != nil {
		t.Error("empty description should be nil")
	}

	// Error cases.
	if _, err := ReconstituteSchedule("bad-1", testScheduleTenant, "Valid", "", false, createdAt, updatedAt); !errors.Is(err, ErrInvalidScheduleID) {
		t.Fatalf("invalid id error = %v, want %v", err, ErrInvalidScheduleID)
	}
	if _, err := ReconstituteSchedule(testScheduleID, "", "Valid", "", false, createdAt, updatedAt); !errors.Is(err, ErrTenantIDCannotBeEmpty) {
		t.Fatalf("empty tenant error = %v, want %v", err, ErrTenantIDCannotBeEmpty)
	}
	if _, err := ReconstituteSchedule(testScheduleID, testScheduleTenant, "", "", false, createdAt, updatedAt); !errors.Is(err, ErrScheduleNameEmpty) {
		t.Fatalf("empty name error = %v, want %v", err, ErrScheduleNameEmpty)
	}
	if _, err := ReconstituteSchedule(testScheduleID, testScheduleTenant, "Valid", strings.Repeat("a", 501), false, createdAt, updatedAt); !errors.Is(err, ErrScheduleDescriptionTooLong) {
		t.Fatalf("long description error = %v, want %v", err, ErrScheduleDescriptionTooLong)
	}
}

func TestScheduleMutations(t *testing.T) {
	name, _ := NewScheduleName("Initial")
	sch, err := NewSchedule(testScheduleID, testScheduleTenant, name, nil, false)
	if err != nil {
		t.Fatalf("NewSchedule: %v", err)
	}

	if err := sch.UpdateDetails(nil, nil); !errors.Is(err, ErrScheduleNameRequired) {
		t.Fatalf("UpdateDetails(nil name) error = %v, want %v", err, ErrScheduleNameRequired)
	}

	newName, _ := NewScheduleName("Updated")
	newDesc, _ := NewScheduleDescription("New description")
	if err := sch.UpdateDetails(newName, newDesc); err != nil {
		t.Fatalf("UpdateDetails() unexpected error = %v", err)
	}
	if sch.Name().Value() != "Updated" || sch.Description().Value() != "New description" {
		t.Fatalf("unexpected updated fields: name=%q desc=%q", sch.Name().Value(), sch.Description().Value())
	}

	emptyDesc, _ := NewScheduleDescription("")
	if err := sch.UpdateDetails(newName, emptyDesc); err != nil {
		t.Fatalf("UpdateDetails(empty desc) unexpected error = %v", err)
	}
	if sch.Description() != nil {
		t.Error("empty description in UpdateDetails should normalize to nil")
	}

	prevUpdated := sch.UpdatedAt()
	sch.SetDefault(false) // no-op
	if !sch.UpdatedAt().Equal(prevUpdated) {
		t.Error("no-op SetDefault should not change UpdatedAt")
	}
	sch.SetDefault(true)
	if !sch.IsDefault() {
		t.Error("IsDefault() = false, want true")
	}
}

func TestDayOfWeekString(t *testing.T) {
	cases := map[DayOfWeek]string{
		Sunday:        "Sunday",
		Monday:        "Monday",
		Tuesday:       "Tuesday",
		Wednesday:     "Wednesday",
		Thursday:      "Thursday",
		Friday:        "Friday",
		Saturday:      "Saturday",
		DayOfWeek(99): "Unknown",
	}
	for dow, want := range cases {
		if got := dow.String(); got != want {
			t.Errorf("DayOfWeek(%d).String() = %q, want %q", dow, got, want)
		}
	}
}
