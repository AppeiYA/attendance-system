package shareddomain

import (
	"testing"
	"time"
)

func TestNewTimezone(t *testing.T) {
	tests := []struct {
		name       string
		value      string
		wantErr    bool
		wantOffset int
	}{
		{name: "UTC", value: "UTC", wantOffset: 0},
		{name: "IANA timezone", value: "Africa/Lagos", wantOffset: 3600},
		{name: "IANA timezone with daylight saving", value: "America/New_York", wantOffset: -5 * 3600},
		{name: "empty name", value: "", wantErr: true},
		{name: "local machine timezone", value: "Local", wantErr: true},
		{name: "unknown timezone", value: "Mars/Olympus_Mons", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timezone, err := NewTimezone(tt.value)
			if tt.wantErr {
				if err != ErrInvalidTimezone {
					t.Errorf("NewTimezone() error = %v, want %v", err, ErrInvalidTimezone)
				}
				if timezone != nil {
					t.Errorf("NewTimezone() = %v, want nil", timezone)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewTimezone() unexpected error = %v", err)
			}
			if timezone.Value() != tt.value {
				t.Errorf("Value() = %q, want %q", timezone.Value(), tt.value)
			}
			if _, offset := time.Date(2026, time.January, 1, 0, 0, 0, 0, timezone.TimeLocation()).Zone(); offset != tt.wantOffset {
				t.Errorf("timezone offset = %d, want %d", offset, tt.wantOffset)
			}
		})
	}
}

func TestTimezoneIsZeroAndEquals(t *testing.T) {
	timezone, err := NewTimezone("Africa/Lagos")
	if err != nil {
		t.Fatalf("NewTimezone() unexpected error = %v", err)
	}
	equivalent, err := NewTimezone("Africa/Lagos")
	if err != nil {
		t.Fatalf("NewTimezone() unexpected error = %v", err)
	}
	different, err := NewTimezone("UTC")
	if err != nil {
		t.Fatalf("NewTimezone() unexpected error = %v", err)
	}

	if timezone.IsZero() || !(&Timezone{}).IsZero() {
		t.Error("Timezone.IsZero() returned an unexpected result")
	}
	if !timezone.Equals(equivalent) || timezone.Equals(different) || !timezone.Equals(timezone) {
		t.Error("Timezone.Equals() returned an unexpected result")
	}

	var nilTimezone *Timezone
	if !nilTimezone.IsZero() || nilTimezone.Value() != "" ||
		nilTimezone.TimeLocation() != nil || nilTimezone.Equals(timezone) ||
		!nilTimezone.Equals(nil) {
		t.Error("nil Timezone methods returned an unexpected result")
	}
}
