package domain

import (
	"testing"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

func mustUser(t *testing.T) *User {
	t.Helper()
	email, err := shareddomain.NewEmail("jane.doe@example.com")
	if err != nil {
		t.Fatalf("NewEmail: %v", err)
	}
	first, err := NewUsername("Jane", FirstName)
	if err != nil {
		t.Fatalf("NewUsername first: %v", err)
	}
	last, err := NewUsername("Doe", LastName)
	if err != nil {
		t.Fatalf("NewUsername last: %v", err)
	}
	hash, err := NewPasswordHash("$2a$10$abcdefghijklmnopqrstuv")
	if err != nil {
		t.Fatalf("NewPasswordHash: %v", err)
	}

	user, err := NewUser("usr-abc123", email, first, last, nil, hash)
	if err != nil {
		t.Fatalf("NewUser: %v", err)
	}
	return user
}

func TestNewUserDefaults(t *testing.T) {
	user := mustUser(t)
	if !user.IsActive() {
		t.Fatal("new user must be active")
	}
	if user.IsEmailVerified() {
		t.Fatal("new user must not be verified")
	}
	if user.PhoneNumber() != nil {
		t.Fatal("optional phone number must stay nil")
	}
}

func TestNewUserRejectsInvalidID(t *testing.T) {
	email, _ := shareddomain.NewEmail("jane.doe@example.com")
	first, _ := NewUsername("Jane", FirstName)
	last, _ := NewUsername("Doe", LastName)
	hash, _ := NewPasswordHash("$2a$10$abcdefghijklmnopqrstuv")

	if _, err := NewUser("tenant-1", email, first, last, nil, hash); err == nil {
		t.Fatal("expected invalid user id error")
	}
}

func TestUserVerifyEmailAndChangePassword(t *testing.T) {
	user := mustUser(t)
	user.VerifyEmail()
	user.VerifyEmail() // idempotent
	if !user.IsEmailVerified() {
		t.Fatal("email must be verified")
	}

	newHash, _ := NewPasswordHash("$2a$10$newhashnewhashnewhash")
	if err := user.ChangePassword(newHash); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if user.PasswordHash().Value() != newHash.Value() {
		t.Fatal("password hash was not replaced")
	}
	if user.AuthVersion() != 1 {
		t.Fatalf("AuthVersion = %d, want 1", user.AuthVersion())
	}
}

func TestUserUpdateProfile(t *testing.T) {
	user := mustUser(t)
	phone, err := shareddomain.NewPhoneNumberFromE164("+2348012345678")
	if err != nil {
		t.Fatalf("phone: %v", err)
	}
	if err := user.UpdateProfile("Janet", "Doe-Smith", phone); err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if user.FirstName().Value() != "Janet" || user.LastName().Value() != "Doe-Smith" {
		t.Fatal("profile names were not updated")
	}
	if user.PhoneNumber().Value() != "+2348012345678" {
		t.Fatalf("phone = %q", user.PhoneNumber().Value())
	}
}

func TestReconstituteUser(t *testing.T) {
	now := time.Now().UTC()
	user, err := ReconstituteUser(
		"usr-abc123",
		"jane.doe@example.com",
		"Jane",
		"Doe",
		"+2348012345678",
		"$2a$10$abcdefghijklmnopqrstuv",
		true,
		false,
		0,
		now,
		now,
	)
	if err != nil {
		t.Fatalf("ReconstituteUser: %v", err)
	}
	if user.AuthVersion() != 0 {
		t.Fatalf("AuthVersion = %d, want 0", user.AuthVersion())
	}
	if !user.IsEmailVerified() || user.IsActive() {
		t.Fatal("reconstituted flags do not match")
	}
}
