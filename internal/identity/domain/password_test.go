package domain

import (
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "minimum length with required composition", password: "Abcdef1!xy", wantErr: false},
		{name: "maximum length", password: strings.Repeat("a", 125) + "A1!", wantErr: false},
		{name: "too short", password: "Abcdef1!x", wantErr: true},
		{name: "too long", password: strings.Repeat("a", 126) + "A1!", wantErr: true},
		{name: "empty", password: "", wantErr: true},
		{name: "common password", password: "password123", wantErr: true},
		{name: "common password uppercase", password: "PASSWORD123", wantErr: true},
		{name: "common password padded", password: "  password123  ", wantErr: true},
		{name: "missing uppercase", password: "abcdefg1!xy", wantErr: true},
		{name: "missing lowercase", password: "ABCDEFG1!XY", wantErr: true},
		{name: "missing number", password: "Abcdefgh!xy", wantErr: true},
		{name: "missing approved special character", password: "Abcdefgh1#y", wantErr: true},
		{name: "approved special character", password: "Abcdefgh1@y", wantErr: false},
		{name: "unicode length counts runes", password: strings.Repeat("é", 7) + "A1!", wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidatePassword() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestNewPassword(t *testing.T) {
	password, err := NewPassword("CorrectHorse1!")
	if err != nil {
		t.Fatalf("NewPassword() error = %v", err)
	}
	if password.Value() != "CorrectHorse1!" {
		t.Fatalf("Value() = %q", password.Value())
	}
}
