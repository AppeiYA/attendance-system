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
		{name: "minimum length", password: "abcdefghij", wantErr: false},
		{name: "maximum length", password: strings.Repeat("a", 128), wantErr: false},
		{name: "too short", password: "abcdefghi", wantErr: true},
		{name: "too long", password: strings.Repeat("a", 129), wantErr: true},
		{name: "empty", password: "", wantErr: true},
		{name: "common password", password: "password123", wantErr: true},
		{name: "common password uppercase", password: "PASSWORD123", wantErr: true},
		{name: "common password padded", password: "  password123  ", wantErr: true},
		{name: "no composition requirement", password: "alllowercase", wantErr: false},
		{name: "unicode length counts runes", password: strings.Repeat("é", 10), wantErr: false},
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
	password, err := NewPassword("correct horse battery")
	if err != nil {
		t.Fatalf("NewPassword() error = %v", err)
	}
	if password.Value() != "correct horse battery" {
		t.Fatalf("Value() = %q", password.Value())
	}
}
