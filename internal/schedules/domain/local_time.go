package domain

import (
	"fmt"
	"strconv"
	"strings"

	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidLocalTime = customerrors.NewBadRequestError("invalid local time: expected HH:MM in 24-hour format")
)

// LocalTime represents a recurring wall-clock time (hour and minute) with no
// date or timezone component.
type LocalTime struct {
	hour   int
	minute int
	valid  bool
}

func NewLocalTime(hour, minute int) (LocalTime, error) {
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return LocalTime{}, ErrInvalidLocalTime
	}
	return LocalTime{hour: hour, minute: minute, valid: true}, nil
}

// ParseLocalTime parses a strict 24-hour "HH:MM" string.
func ParseLocalTime(value string) (LocalTime, error) {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) != 5 || trimmed[2] != ':' {
		return LocalTime{}, ErrInvalidLocalTime
	}
	hour, err := strconv.Atoi(trimmed[:2])
	if err != nil {
		return LocalTime{}, ErrInvalidLocalTime
	}
	minute, err := strconv.Atoi(trimmed[3:])
	if err != nil {
		return LocalTime{}, ErrInvalidLocalTime
	}
	return NewLocalTime(hour, minute)
}

func (lt LocalTime) Hour() int {
	return lt.hour
}

func (lt LocalTime) Minute() int {
	return lt.minute
}

func (lt LocalTime) IsValid() bool {
	return lt.valid && lt.hour >= 0 && lt.hour <= 23 && lt.minute >= 0 && lt.minute <= 59
}

func (lt LocalTime) MinutesSinceMidnight() int {
	return lt.hour*60 + lt.minute
}

func (lt LocalTime) String() string {
	if !lt.IsValid() {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", lt.hour, lt.minute)
}

func (lt LocalTime) Before(other LocalTime) bool {
	return lt.MinutesSinceMidnight() < other.MinutesSinceMidnight()
}

func (lt LocalTime) After(other LocalTime) bool {
	return lt.MinutesSinceMidnight() > other.MinutesSinceMidnight()
}

func (lt LocalTime) Equals(other LocalTime) bool {
	return lt.valid == other.valid && lt.hour == other.hour && lt.minute == other.minute
}
