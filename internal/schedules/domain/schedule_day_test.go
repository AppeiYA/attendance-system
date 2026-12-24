package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	testScheduleID     = "sch-abc123"
	testScheduleDayID  = "sdy-abc123"
	testShiftDefID     = "shd-morning1"
	testShiftDefID2    = "shd-evening2"
	testScheduleTenant = "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b"
	testOtherTenant    = "9f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8c"
	testOtherDayID     = "sdy-other999"
)

func mustLocalTime(t *testing.T, value string) LocalTime {
	t.Helper()
	lt, err := ParseLocalTime(value)
	if err != nil {
		t.Fatalf("ParseLocalTime(%q): %v", value, err)
	}
	return lt
}

func TestLocalTime(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantH   int
		wantM   int
		wantErr bool
	}{
		{name: "midnight is valid", input: "00:00", wantH: 0, wantM: 0},
		{name: "morning", input: "09:30", wantH: 9, wantM: 30},
		{name: "end of day", input: "23:59", wantH: 23, wantM: 59},
		{name: "trimmed", input: " 08:15 ", wantH: 8, wantM: 15},
		{name: "empty", input: "", wantErr: true},
		{name: "single digit hour", input: "9:00", wantErr: true},
		{name: "hour out of range", input: "24:00", wantErr: true},
		{name: "minute out of range", input: "12:60", wantErr: true},
		{name: "negative hour", input: "-1:00", wantErr: true},
		{name: "bad separator", input: "09-30", wantErr: true},
		{name: "non-numeric", input: "aa:bb", wantErr: true},
		{name: "non-numeric minutes", input: "09:bb", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLocalTime(tt.input)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidLocalTime) {
					t.Fatalf("ParseLocalTime(%q) error = %v, want %v", tt.input, err, ErrInvalidLocalTime)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseLocalTime(%q) unexpected error = %v", tt.input, err)
			}
			if !got.IsValid() || got.Hour() != tt.wantH || got.Minute() != tt.wantM {
				t.Fatalf("ParseLocalTime(%q) = %+v, want %02d:%02d", tt.input, got, tt.wantH, tt.wantM)
			}
			if got.String() != strings.TrimSpace(tt.input) {
				t.Errorf("String() = %q, want %q", got.String(), strings.TrimSpace(tt.input))
			}
		})
	}

	var zero LocalTime
	if zero.IsValid() || zero.String() != "" {
		t.Error("zero LocalTime must be invalid with empty string")
	}
	midnight := mustLocalTime(t, "00:00")
	nine := mustLocalTime(t, "09:00")
	if !midnight.IsValid() || !midnight.Before(nine) || !nine.After(midnight) || midnight.Equals(nine) {
		t.Error("LocalTime comparison helpers returned unexpected result")
	}
}

func TestScheduleDayValidAndInvalidWeekdays(t *testing.T) {
	working, err := NewScheduleDay(testScheduleDayID, testScheduleTenant, testScheduleID, Monday, true)
	if err != nil {
		t.Fatalf("NewScheduleDay working unexpected error = %v", err)
	}
	if working.ID() != testScheduleDayID ||
		working.TenantID() != testScheduleTenant ||
		working.ScheduleID() != testScheduleID ||
		working.DayOfWeek() != Monday ||
		!working.IsWorkingDay() {
		t.Fatalf("unexpected working ScheduleDay: %+v", working)
	}

	nonWorking, err := NewScheduleDay(testScheduleDayID, testScheduleTenant, testScheduleID, Sunday, false)
	if err != nil {
		t.Fatalf("NewScheduleDay non-working unexpected error = %v", err)
	}
	if nonWorking.IsWorkingDay() || nonWorking.DayOfWeek() != Sunday {
		t.Fatalf("unexpected non-working ScheduleDay: %+v", nonWorking)
	}

	for _, invalid := range []DayOfWeek{-1, 7, 100} {
		if _, err := NewScheduleDay(testScheduleDayID, testScheduleTenant, testScheduleID, invalid, true); !errors.Is(err, ErrInvalidScheduleDayOfWeek) {
			t.Fatalf("dayOfWeek %d error = %v, want %v", invalid, err, ErrInvalidScheduleDayOfWeek)
		}
		if _, err := ReconstituteScheduleDay(testScheduleDayID, testScheduleTenant, testScheduleID, int(invalid), true, nil); !errors.Is(err, ErrInvalidScheduleDayOfWeek) {
			t.Fatalf("reconstitute dayOfWeek %d error = %v, want %v", invalid, err, ErrInvalidScheduleDayOfWeek)
		}
	}

	if _, err := NewScheduleDay("bad-123", testScheduleTenant, testScheduleID, Monday, true); !errors.Is(err, ErrInvalidScheduleDayID) {
		t.Fatalf("invalid schedule day ID error = %v, want %v", err, ErrInvalidScheduleDayID)
	}
	if _, err := NewScheduleDay("sdy", testScheduleTenant, testScheduleID, Monday, true); !errors.Is(err, ErrInvalidScheduleDayID) {
		t.Fatalf("bare schedule day prefix error = %v, want %v", err, ErrInvalidScheduleDayID)
	}
	if _, err := NewScheduleDay(testScheduleDayID, " ", testScheduleID, Monday, true); !errors.Is(err, ErrTenantIDCannotBeEmpty) {
		t.Fatalf("empty tenant ID error = %v, want %v", err, ErrTenantIDCannotBeEmpty)
	}
	if _, err := NewScheduleDay(testScheduleDayID, testScheduleTenant, "bad-123", Monday, true); !errors.Is(err, ErrInvalidScheduleID) {
		t.Fatalf("invalid schedule ID error = %v, want %v", err, ErrInvalidScheduleID)
	}
}

func TestShiftDefinitionDaytimeAndOvernight(t *testing.T) {
	daytime, err := NewShiftDefinition(
		testShiftDefID,
		testScheduleTenant,
		testScheduleDayID,
		"Day Shift",
		mustLocalTime(t, "09:00"),
		mustLocalTime(t, "17:00"),
		false,
		30*time.Minute,
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("NewShiftDefinition daytime unexpected error = %v", err)
	}
	if daytime.Duration() != 8*time.Hour {
		t.Errorf("daytime Duration() = %v, want 8h", daytime.Duration())
	}
	if daytime.EndsNextDay() {
		t.Error("daytime EndsNextDay() = true, want false")
	}
	if daytime.BreakDuration() != 30*time.Minute {
		t.Errorf("BreakDuration() = %v, want 30m", daytime.BreakDuration())
	}
	if daytime.GracePeriod() != 15*time.Minute {
		t.Errorf("GracePeriod() = %v, want 15m", daytime.GracePeriod())
	}
	var zeroShift ShiftDefinition
	if zeroShift.Duration() != 0 {
		t.Errorf("zero ShiftDefinition.Duration() = %v, want 0", zeroShift.Duration())
	}

	overnight, err := NewShiftDefinition(
		testShiftDefID2,
		testScheduleTenant,
		testScheduleDayID,
		"Night Shift",
		mustLocalTime(t, "22:00"),
		mustLocalTime(t, "06:00"),
		true,
		45*time.Minute,
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("NewShiftDefinition overnight unexpected error = %v", err)
	}
	if overnight.Duration() != 8*time.Hour {
		t.Errorf("overnight Duration() = %v, want 8h", overnight.Duration())
	}
	if !overnight.EndsNextDay() {
		t.Error("overnight EndsNextDay() = false, want true")
	}
}

func TestShiftDefinitionValidation(t *testing.T) {
	start := mustLocalTime(t, "09:00")
	end := mustLocalTime(t, "17:00")

	tests := []struct {
		name        string
		id          string
		tenantID    string
		dayID       string
		shiftName   string
		start       LocalTime
		end         LocalTime
		endsNextDay bool
		breakDur    time.Duration
		grace       time.Duration
		wantErr     error
	}{
		{
			name: "invalid shift id", id: "bad-1", tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Day", start: start, end: end, wantErr: ErrInvalidShiftDefinitionID,
		},
		{
			name: "empty tenant id", id: testShiftDefID, tenantID: " ", dayID: testScheduleDayID,
			shiftName: "Day", start: start, end: end, wantErr: ErrTenantIDCannotBeEmpty,
		},
		{
			name: "invalid schedule day id", id: testShiftDefID, tenantID: testScheduleTenant, dayID: "sch-1",
			shiftName: "Day", start: start, end: end, wantErr: ErrInvalidScheduleDayID,
		},
		{
			name: "empty name", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "  ", start: start, end: end, wantErr: ErrShiftNameEmpty,
		},
		{
			name: "name too long", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: strings.Repeat("a", 101), start: start, end: end, wantErr: ErrShiftNameTooLong,
		},
		{
			name: "uninitialized start time", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Day", start: LocalTime{}, end: end, wantErr: ErrInvalidLocalTime,
		},
		{
			name: "uninitialized end time", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Day", start: start, end: LocalTime{}, wantErr: ErrInvalidLocalTime,
		},
		{
			name: "end before start without endsNextDay", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Night", start: mustLocalTime(t, "22:00"), end: mustLocalTime(t, "06:00"), endsNextDay: false, wantErr: ErrEndTimeBeforeStartTime,
		},
		{
			name: "equal start and end without endsNextDay", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Zero", start: start, end: start, endsNextDay: false, wantErr: ErrShiftStartAndEndEqual,
		},
		{
			name: "negative break duration", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Day", start: start, end: end, breakDur: -time.Minute, wantErr: ErrInvalidBreakDuration,
		},
		{
			name: "negative grace period", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Day", start: start, end: end, grace: -time.Minute, wantErr: ErrInvalidGracePeriod,
		},
		{
			name: "break exceeds daytime shift duration", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Day", start: start, end: end, breakDur: 8*time.Hour + time.Minute, wantErr: ErrBreakExceedsShiftDuration,
		},
		{
			name: "grace exceeds daytime shift duration", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Day", start: start, end: end, grace: 8*time.Hour + time.Minute, wantErr: ErrGraceExceedsShiftDuration,
		},
		{
			name: "break exceeds overnight shift duration", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Night", start: mustLocalTime(t, "22:00"), end: mustLocalTime(t, "06:00"), endsNextDay: true,
			breakDur: 8*time.Hour + time.Minute, wantErr: ErrBreakExceedsShiftDuration,
		},
		{
			name: "grace exceeds overnight shift duration", id: testShiftDefID, tenantID: testScheduleTenant, dayID: testScheduleDayID,
			shiftName: "Night", start: mustLocalTime(t, "22:00"), end: mustLocalTime(t, "06:00"), endsNextDay: true,
			grace: 8*time.Hour + time.Minute, wantErr: ErrGraceExceedsShiftDuration,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewShiftDefinition(
				tt.id,
				tt.tenantID,
				tt.dayID,
				tt.shiftName,
				tt.start,
				tt.end,
				tt.endsNextDay,
				tt.breakDur,
				tt.grace,
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewShiftDefinition() error = %v, want %v", err, tt.wantErr)
			}
			if got != nil {
				t.Fatalf("NewShiftDefinition() = %v, want nil", got)
			}
		})
	}
}

func TestShiftDefinitionMutationsAndReconstitution(t *testing.T) {
	shift, err := ReconstituteShiftDefinition(
		testShiftDefID,
		testScheduleTenant,
		testScheduleDayID,
		"Standard Day",
		"09:00",
		"17:00",
		false,
		30*time.Minute,
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("ReconstituteShiftDefinition() unexpected error = %v", err)
	}
	if shift.StartTime().String() != "09:00" || shift.EndTime().String() != "17:00" {
		t.Fatalf("unexpected reconstituted times: %s - %s", shift.StartTime(), shift.EndTime())
	}

	if err := shift.Rename(" "); !errors.Is(err, ErrShiftNameEmpty) {
		t.Fatalf("Rename empty error = %v, want %v", err, ErrShiftNameEmpty)
	}
	if err := shift.Rename("Night Rotation"); err != nil || shift.Name() != "Night Rotation" {
		t.Fatalf("Rename = (%q, %v)", shift.Name(), err)
	}

	if err := shift.UpdateTiming(
		mustLocalTime(t, "22:00"),
		mustLocalTime(t, "06:00"),
		false,
		30*time.Minute,
		10*time.Minute,
	); !errors.Is(err, ErrEndTimeBeforeStartTime) {
		t.Fatalf("UpdateTiming invalid error = %v, want %v", err, ErrEndTimeBeforeStartTime)
	}
	if err := shift.UpdateTiming(
		mustLocalTime(t, "22:00"),
		mustLocalTime(t, "06:00"),
		true,
		30*time.Minute,
		10*time.Minute,
	); err != nil {
		t.Fatalf("UpdateTiming overnight unexpected error = %v", err)
	}
	if shift.Duration() != 8*time.Hour || !shift.EndsNextDay() {
		t.Fatalf("unexpected updated timing: duration=%v endsNextDay=%v", shift.Duration(), shift.EndsNextDay())
	}

	// Invalid persisted strings.
	if _, err := ReconstituteShiftDefinition(testShiftDefID, testScheduleTenant, testScheduleDayID, "Bad", "25:00", "17:00", false, 0, 0); !errors.Is(err, ErrInvalidLocalTime) {
		t.Fatalf("reconstitute invalid start time error = %v, want %v", err, ErrInvalidLocalTime)
	}
	if _, err := ReconstituteShiftDefinition(testShiftDefID, testScheduleTenant, testScheduleDayID, "Bad", "09:00", "not-a-time", false, 0, 0); !errors.Is(err, ErrInvalidLocalTime) {
		t.Fatalf("reconstitute invalid end time error = %v, want %v", err, ErrInvalidLocalTime)
	}
}

func TestScheduleDayShiftAssociations(t *testing.T) {
	morning, err := NewShiftDefinition(
		testShiftDefID,
		testScheduleTenant,
		testScheduleDayID,
		"Morning Shift",
		mustLocalTime(t, "06:00"),
		mustLocalTime(t, "14:00"),
		false,
		30*time.Minute,
		10*time.Minute,
	)
	if err != nil {
		t.Fatalf("NewShiftDefinition morning: %v", err)
	}
	evening, err := NewShiftDefinition(
		testShiftDefID2,
		testScheduleTenant,
		testScheduleDayID,
		"Evening Shift",
		mustLocalTime(t, "14:00"),
		mustLocalTime(t, "22:00"),
		false,
		30*time.Minute,
		10*time.Minute,
	)
	if err != nil {
		t.Fatalf("NewShiftDefinition evening: %v", err)
	}

	// Multiple shifts on one working day.
	day, err := ReconstituteScheduleDay(
		testScheduleDayID,
		testScheduleTenant,
		testScheduleID,
		int(Tuesday),
		true,
		[]*ShiftDefinition{morning, evening},
	)
	if err != nil {
		t.Fatalf("ReconstituteScheduleDay with multiple shifts unexpected error = %v", err)
	}
	if len(day.Shifts()) != 2 {
		t.Fatalf("Shifts() len = %d, want 2", len(day.Shifts()))
	}

	// Duplicate shift rejected.
	if err := day.AddShift(morning); !errors.Is(err, ErrShiftAlreadyExists) {
		t.Fatalf("AddShift duplicate error = %v, want %v", err, ErrShiftAlreadyExists)
	}

	// Mismatched tenant or scheduleDay rejected.
	otherTenantShift, _ := NewShiftDefinition("shd-other1", testOtherTenant, testScheduleDayID, "Other", mustLocalTime(t, "09:00"), mustLocalTime(t, "17:00"), false, 0, 0)
	if err := day.AddShift(otherTenantShift); !errors.Is(err, ErrShiftTenantMismatch) {
		t.Fatalf("AddShift other tenant error = %v, want %v", err, ErrShiftTenantMismatch)
	}
	otherDayShift, _ := NewShiftDefinition("shd-other2", testScheduleTenant, testOtherDayID, "Other", mustLocalTime(t, "09:00"), mustLocalTime(t, "17:00"), false, 0, 0)
	if err := day.AddShift(otherDayShift); !errors.Is(err, ErrShiftDayMismatch) {
		t.Fatalf("AddShift other day error = %v, want %v", err, ErrShiftDayMismatch)
	}

	// Cannot convert working day with shifts into non-working day.
	if err := day.SetWorkingDay(false); !errors.Is(err, ErrNonWorkingDayCannotHaveShift) {
		t.Fatalf("SetWorkingDay(false) with shifts error = %v, want %v", err, ErrNonWorkingDayCannotHaveShift)
	}

	// Non-working day rejects shifts on AddShift and ReconstituteScheduleDay.
	offDay, _ := NewScheduleDay(testScheduleDayID, testScheduleTenant, testScheduleID, Sunday, false)
	if offDay.Shifts() != nil {
		t.Error("empty schedule day Shifts() should be nil")
	}
	if err := offDay.AddShift(morning); !errors.Is(err, ErrNonWorkingDayCannotHaveShift) {
		t.Fatalf("non-working AddShift error = %v, want %v", err, ErrNonWorkingDayCannotHaveShift)
	}
	if err := day.AddShift(nil); !errors.Is(err, ErrShiftDefinitionRequired) {
		t.Fatalf("AddShift(nil) error = %v, want %v", err, ErrShiftDefinitionRequired)
	}
	if _, err := ReconstituteScheduleDay(
		"bad-id",
		testScheduleTenant,
		testScheduleID,
		int(Tuesday),
		true,
		nil,
	); !errors.Is(err, ErrInvalidScheduleDayID) {
		t.Fatalf("reconstitute invalid day ID error = %v, want %v", err, ErrInvalidScheduleDayID)
	}
	if _, err := ReconstituteScheduleDay(
		testScheduleDayID,
		testScheduleTenant,
		testScheduleID,
		int(Sunday),
		false,
		[]*ShiftDefinition{morning},
	); !errors.Is(err, ErrNonWorkingDayCannotHaveShift) {
		t.Fatalf("reconstitute non-working day with shift error = %v, want %v", err, ErrNonWorkingDayCannotHaveShift)
	}

	// Removing all shifts allows marking the day non-working.
	if !day.RemoveShift(morning.ID()) || !day.RemoveShift(evening.ID()) || day.RemoveShift("shd-missing") {
		t.Fatal("RemoveShift returned unexpected result")
	}
	if err := day.SetWorkingDay(false); err != nil {
		t.Fatalf("SetWorkingDay(false) after removing shifts error = %v", err)
	}
}
