package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

const (
	testInvitationID   = "eiv-abc123"
	testInvitedBy      = "usr-admin1"
	testInvitedEmail   = "new.hire@example.com"
	testTokenHashValue = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
)

func TestNewInvitationTokenHash(t *testing.T) {
	hash, err := NewInvitationTokenHash("  " + testTokenHashValue + "  ")
	if err != nil {
		t.Fatalf("NewInvitationTokenHash() unexpected error = %v", err)
	}
	if hash.Value() != testTokenHashValue {
		t.Errorf("Value() = %q, want %q", hash.Value(), testTokenHashValue)
	}
	if hash.IsZero() {
		t.Error("IsZero() = true, want false")
	}

	for _, invalid := range []string{
		"", "   \t ", "short", strings.Repeat("a", 63), strings.Repeat("A", 64), strings.Repeat("g", 64),
	} {
		got, err := NewInvitationTokenHash(invalid)
		if !errors.Is(err, ErrInvalidInvitationTokenHash) {
			t.Fatalf("NewInvitationTokenHash(%q) error = %v, want %v", invalid, err, ErrInvalidInvitationTokenHash)
		}
		if got != nil {
			t.Fatalf("NewInvitationTokenHash(%q) = %v, want nil", invalid, got)
		}
	}

	var nilHash *InvitationTokenHash
	if nilHash.Value() != "" || !nilHash.IsZero() {
		t.Error("nil InvitationTokenHash must return empty value and IsZero=true")
	}

	sameHash, _ := NewInvitationTokenHash(testTokenHashValue)
	otherHash, _ := NewInvitationTokenHash(strings.Repeat("a", 64))
	if !hash.Equals(sameHash) || hash.Equals(otherHash) || hash.Equals(nil) || !nilHash.Equals(nil) {
		t.Error("InvitationTokenHash.Equals() returned unexpected result")
	}
}

func TestInvitationStatus(t *testing.T) {
	for _, raw := range []string{"PENDING", "DELIVERED", "FAILED", "ACCEPTED", "REVOKED", "EXPIRED"} {
		st, err := ParseInvitationStatus(raw)
		if err != nil || !st.IsValid() || st.String() != raw {
			t.Fatalf("ParseInvitationStatus(%q) = (%q, %v)", raw, st, err)
		}
	}
	if _, err := ParseInvitationStatus("CANCELLED"); !errors.Is(err, ErrInvalidInvitationStatus) {
		t.Fatalf("ParseInvitationStatus invalid error = %v, want %v", err, ErrInvalidInvitationStatus)
	}

	if InvitationStatusPending.IsTerminal() || InvitationStatusDelivered.IsTerminal() || InvitationStatusFailed.IsTerminal() {
		t.Error("non-terminal statuses reported IsTerminal=true")
	}
	if !InvitationStatusAccepted.IsTerminal() || !InvitationStatusRevoked.IsTerminal() || !InvitationStatusExpired.IsTerminal() {
		t.Error("terminal statuses reported IsTerminal=false")
	}
}

func TestInvitationStatusCanTransitionTo(t *testing.T) {
	statuses := []InvitationStatus{
		InvitationStatusPending,
		InvitationStatusDelivered,
		InvitationStatusFailed,
		InvitationStatusAccepted,
		InvitationStatusRevoked,
		InvitationStatusExpired,
	}
	allowed := map[InvitationStatus]map[InvitationStatus]bool{
		InvitationStatusPending: {
			InvitationStatusDelivered: true,
			InvitationStatusAccepted:  true,
			InvitationStatusRevoked:   true,
			InvitationStatusExpired:   true,
			InvitationStatusFailed:    true,
		},
		InvitationStatusDelivered: {
			InvitationStatusPending:  true,
			InvitationStatusAccepted: true,
			InvitationStatusRevoked:  true,
			InvitationStatusExpired:  true,
		},
		InvitationStatusFailed: {
			InvitationStatusPending:   true,
			InvitationStatusDelivered: true,
			InvitationStatusRevoked:   true,
			InvitationStatusExpired:   true,
		},
		InvitationStatusExpired: {
			InvitationStatusPending: true,
		},
	}

	for _, from := range statuses {
		for _, to := range statuses {
			want := allowed[from][to]
			if got := from.CanTransitionTo(to); got != want {
				t.Errorf("%s.CanTransitionTo(%s) = %v, want %v", from, to, got, want)
			}
		}
	}

	if (InvitationStatus("UNKNOWN")).CanTransitionTo(InvitationStatusPending) {
		t.Error("unknown source status must not transition")
	}
	if InvitationStatusPending.CanTransitionTo(InvitationStatus("UNKNOWN")) {
		t.Error("valid source must not transition to an unknown status")
	}
}

type invitationArgs struct {
	id           string
	tenantID     string
	membershipID string
	invitedBy    string
	invitedEmail *shareddomain.Email
	tokenHash    *InvitationTokenHash
	expiresAt    time.Time
}

func validInvitationArgs(t *testing.T) invitationArgs {
	t.Helper()

	email, err := shareddomain.NewEmail(testInvitedEmail)
	if err != nil {
		t.Fatalf("NewEmail: %v", err)
	}
	hash, err := NewInvitationTokenHash(testTokenHashValue)
	if err != nil {
		t.Fatalf("NewInvitationTokenHash: %v", err)
	}

	return invitationArgs{
		id:           testInvitationID,
		tenantID:     testTenantID,
		membershipID: testMembershipID,
		invitedBy:    testInvitedBy,
		invitedEmail: email,
		tokenHash:    hash,
		expiresAt:    time.Now().UTC().Add(48 * time.Hour),
	}
}

func (a invitationArgs) newInvitation() (*Invitation, error) {
	return NewInvitation(
		a.id,
		a.tenantID,
		a.membershipID,
		a.invitedBy,
		a.invitedEmail,
		a.tokenHash,
		a.expiresAt,
	)
}

func TestNewInvitation(t *testing.T) {
	args := validInvitationArgs(t)
	args.expiresAt = time.Now().In(time.FixedZone("WAT", 3600)).Add(24 * time.Hour)
	before := time.Now().UTC()

	inv, err := args.newInvitation()
	if err != nil {
		t.Fatalf("NewInvitation() unexpected error = %v", err)
	}
	after := time.Now().UTC()

	if inv.ID() != args.id {
		t.Errorf("ID() = %q, want %q", inv.ID(), args.id)
	}
	if inv.TenantID() != args.tenantID {
		t.Errorf("TenantID() = %q, want %q", inv.TenantID(), args.tenantID)
	}
	if inv.MembershipID() != args.membershipID {
		t.Errorf("MembershipID() = %q, want %q", inv.MembershipID(), args.membershipID)
	}
	if inv.InvitedBy() != args.invitedBy {
		t.Errorf("InvitedBy() = %q, want %q", inv.InvitedBy(), args.invitedBy)
	}
	if !inv.InvitedEmail().Equals(args.invitedEmail) {
		t.Errorf("InvitedEmail() = %q, want %q", inv.InvitedEmail().Value(), args.invitedEmail.Value())
	}
	if !inv.TokenHash().Equals(args.tokenHash) {
		t.Errorf("TokenHash() = %q, want %q", inv.TokenHash().Value(), args.tokenHash.Value())
	}
	if inv.Status() != InvitationStatusPending {
		t.Errorf("Status() = %q, want %q", inv.Status(), InvitationStatusPending)
	}
	if !inv.ExpiresAt().Equal(args.expiresAt) || inv.ExpiresAt().Location() != time.UTC {
		t.Errorf("ExpiresAt() = %v, want %v in UTC", inv.ExpiresAt(), args.expiresAt.UTC())
	}
	if inv.AcceptedAt() != nil || inv.RevokedAt() != nil {
		t.Error("AcceptedAt() and RevokedAt() must be nil on creation")
	}
	if inv.CreatedAt().Before(before) || inv.CreatedAt().After(after) {
		t.Errorf("CreatedAt() = %v, want between %v and %v", inv.CreatedAt(), before, after)
	}
	if !inv.CreatedAt().Equal(inv.UpdatedAt()) {
		t.Errorf("UpdatedAt() = %v, want creation time %v", inv.UpdatedAt(), inv.CreatedAt())
	}
}

func TestNewInvitationValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*invitationArgs)
		wantErr error
	}{
		{name: "empty id", mutate: func(a *invitationArgs) { a.id = "" }, wantErr: ErrInvalidInvitationID},
		{name: "wrong id prefix", mutate: func(a *invitationArgs) { a.id = "emp-123" }, wantErr: ErrInvalidInvitationID},
		{name: "bare prefix", mutate: func(a *invitationArgs) { a.id = "eiv" }, wantErr: ErrInvalidInvitationID},
		{name: "empty tenant id", mutate: func(a *invitationArgs) { a.tenantID = "  " }, wantErr: ErrTenantIDCannotBeEmpty},
		{name: "invalid membership id", mutate: func(a *invitationArgs) { a.membershipID = "usr-123" }, wantErr: ErrInvalidMembershipID},
		{name: "empty invited by", mutate: func(a *invitationArgs) { a.invitedBy = " " }, wantErr: ErrInvalidInvitedBy},
		{name: "nil email", mutate: func(a *invitationArgs) { a.invitedEmail = nil }, wantErr: ErrInvalidInvitedEmail},
		{name: "zero email", mutate: func(a *invitationArgs) { a.invitedEmail = &shareddomain.Email{} }, wantErr: ErrInvalidInvitedEmail},
		{name: "nil token hash", mutate: func(a *invitationArgs) { a.tokenHash = nil }, wantErr: ErrInvalidInvitationTokenHash},
		{name: "zero token hash", mutate: func(a *invitationArgs) { a.tokenHash = &InvitationTokenHash{} }, wantErr: ErrInvalidInvitationTokenHash},
		{name: "zero expiry", mutate: func(a *invitationArgs) { a.expiresAt = time.Time{} }, wantErr: ErrInvalidInvitationExpiry},
		{name: "past expiry", mutate: func(a *invitationArgs) { a.expiresAt = time.Now().UTC().Add(-time.Minute) }, wantErr: ErrInvalidInvitationExpiry},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := validInvitationArgs(t)
			tt.mutate(&args)

			inv, err := args.newInvitation()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewInvitation() error = %v, want %v", err, tt.wantErr)
			}
			if inv != nil {
				t.Fatalf("NewInvitation() = %v, want nil", inv)
			}
		})
	}
}

func TestReconstituteInvitation(t *testing.T) {
	createdAt := time.Date(2025, time.March, 1, 9, 0, 0, 0, time.FixedZone("WAT", 3600))
	expiresAt := createdAt.Add(48 * time.Hour)
	acceptedAt := createdAt.Add(2 * time.Hour)
	updatedAt := createdAt.Add(3 * time.Hour)

	inv, err := ReconstituteInvitation(
		testInvitationID,
		testTenantID,
		testMembershipID,
		testInvitedBy,
		testInvitedEmail,
		testTokenHashValue,
		"ACCEPTED",
		expiresAt,
		&acceptedAt,
		nil,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("ReconstituteInvitation() unexpected error = %v", err)
	}

	if inv.Status() != InvitationStatusAccepted {
		t.Errorf("Status() = %q, want ACCEPTED", inv.Status())
	}
	if !inv.UpdatedAt().Equal(updatedAt) || inv.UpdatedAt().Location() != time.UTC {
		t.Errorf("UpdatedAt() = %v, want %v in UTC", inv.UpdatedAt(), updatedAt.UTC())
	}
	if inv.AcceptedAt() == nil || !inv.AcceptedAt().Equal(acceptedAt) || inv.AcceptedAt().Location() != time.UTC {
		t.Errorf("AcceptedAt() = %v, want %v in UTC", inv.AcceptedAt(), acceptedAt.UTC())
	}
	// Returned timestamp pointer must be a defensive copy.
	gotAccepted := inv.AcceptedAt()
	*gotAccepted = gotAccepted.Add(24 * time.Hour)
	if !inv.AcceptedAt().Equal(acceptedAt) {
		t.Error("AcceptedAt() returned mutable internal pointer")
	}
}

func TestReconstituteInvitationValidation(t *testing.T) {
	createdAt := time.Date(2025, time.March, 1, 9, 0, 0, 0, time.UTC)
	expiresAt := createdAt.Add(48 * time.Hour)
	updatedAt := createdAt.Add(time.Minute)
	ts := createdAt.Add(time.Hour)

	newArgs := func() []any {
		return []any{
			testInvitationID,
			testTenantID,
			testMembershipID,
			testInvitedBy,
			testInvitedEmail,
			testTokenHashValue,
			"PENDING",
			expiresAt,
			(*time.Time)(nil),
			(*time.Time)(nil),
			createdAt,
			updatedAt,
		}
	}

	tests := []struct {
		name    string
		mutate  func([]any)
		wantErr error
	}{
		{name: "invalid id", mutate: func(a []any) { a[0] = "bad" }, wantErr: ErrInvalidInvitationID},
		{name: "empty tenant", mutate: func(a []any) { a[1] = "" }, wantErr: ErrTenantIDCannotBeEmpty},
		{name: "invalid membership", mutate: func(a []any) { a[2] = "bad" }, wantErr: ErrInvalidMembershipID},
		{name: "empty invited by", mutate: func(a []any) { a[3] = "" }, wantErr: ErrInvalidInvitedBy},
		{name: "invalid email", mutate: func(a []any) { a[4] = "not-an-email" }, wantErr: ErrInvalidInvitedEmail},
		{name: "empty token hash", mutate: func(a []any) { a[5] = "" }, wantErr: ErrInvalidInvitationTokenHash},
		{name: "invalid status", mutate: func(a []any) { a[6] = "UNKNOWN" }, wantErr: ErrInvalidInvitationStatus},
		{name: "zero expiry", mutate: func(a []any) { a[7] = time.Time{} }, wantErr: ErrInvalidInvitationExpiry},
		{
			name: "accepted without acceptedAt",
			mutate: func(a []any) {
				a[6] = "ACCEPTED"
			},
			wantErr: ErrInconsistentInvitationState,
		},
		{
			name: "accepted with revokedAt",
			mutate: func(a []any) {
				a[6] = "ACCEPTED"
				a[8] = &ts
				a[9] = &ts
			},
			wantErr: ErrInconsistentInvitationState,
		},
		{
			name: "revoked without revokedAt",
			mutate: func(a []any) {
				a[6] = "REVOKED"
			},
			wantErr: ErrInconsistentInvitationState,
		},
		{
			name: "pending with acceptedAt",
			mutate: func(a []any) {
				a[8] = &ts
			},
			wantErr: ErrInconsistentInvitationState,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := newArgs()
			tt.mutate(args)

			inv, err := ReconstituteInvitation(
				args[0].(string),
				args[1].(string),
				args[2].(string),
				args[3].(string),
				args[4].(string),
				args[5].(string),
				args[6].(string),
				args[7].(time.Time),
				args[8].(*time.Time),
				args[9].(*time.Time),
				args[10].(time.Time),
				args[11].(time.Time),
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ReconstituteInvitation() error = %v, want %v", err, tt.wantErr)
			}
			if inv != nil {
				t.Fatalf("ReconstituteInvitation() = %v, want nil", inv)
			}
		})
	}
}

func TestInvitationLifecycle(t *testing.T) {
	t.Run("pending -> failed -> delivered -> accepted", func(t *testing.T) {
		inv, err := validInvitationArgs(t).newInvitation()
		if err != nil {
			t.Fatalf("newInvitation: %v", err)
		}

		// A queued message may reach the invitee before its delivery status update commits.
		if !inv.CanAccept(time.Now().UTC()) {
			t.Fatal("pending invitation should accept while delivery status is being recorded")
		}

		if err := inv.MarkFailed(); err != nil {
			t.Fatalf("MarkFailed() unexpected error = %v", err)
		}
		if inv.Status() != InvitationStatusFailed {
			t.Fatalf("Status() = %q, want FAILED", inv.Status())
		}
		if err := inv.MarkFailed(); err != nil {
			t.Fatalf("idempotent MarkFailed() error = %v", err)
		}

		if err := inv.MarkDelivered(); err != nil {
			t.Fatalf("MarkDelivered() from FAILED unexpected error = %v", err)
		}
		if inv.Status() != InvitationStatusDelivered {
			t.Fatalf("Status() = %q, want DELIVERED", inv.Status())
		}
		if err := inv.MarkDelivered(); err != nil {
			t.Fatalf("idempotent MarkDelivered() error = %v", err)
		}
		if err := inv.MarkFailed(); !errors.Is(err, ErrInvalidInvitationStatusTransition) {
			t.Fatalf("MarkFailed() from DELIVERED error = %v, want %v", err, ErrInvalidInvitationStatusTransition)
		}

		acceptAt := inv.ExpiresAt().Add(-time.Hour)
		if !inv.CanAccept(acceptAt) {
			t.Error("CanAccept() = false, want true")
		}
		if err := inv.Accept(time.Time{}); !errors.Is(err, ErrInvalidInvitationTimestamp) {
			t.Fatalf("Accept(zero) error = %v, want %v", err, ErrInvalidInvitationTimestamp)
		}
		if err := inv.Accept(acceptAt); err != nil {
			t.Fatalf("Accept() unexpected error = %v", err)
		}
		if inv.Status() != InvitationStatusAccepted || inv.AcceptedAt() == nil || !inv.AcceptedAt().Equal(acceptAt) {
			t.Fatalf("unexpected accepted state: status=%q acceptedAt=%v", inv.Status(), inv.AcceptedAt())
		}

		// Terminal ACCEPTED rejects subsequent transitions.
		if err := inv.Accept(acceptAt); !errors.Is(err, ErrInvitationAlreadyAccepted) {
			t.Fatalf("second Accept() error = %v, want %v", err, ErrInvitationAlreadyAccepted)
		}
		if err := inv.Revoke(acceptAt); !errors.Is(err, ErrInvalidInvitationStatusTransition) {
			t.Fatalf("Revoke after Accept error = %v, want %v", err, ErrInvalidInvitationStatusTransition)
		}
		if err := inv.Expire(inv.ExpiresAt().Add(time.Minute)); !errors.Is(err, ErrInvalidInvitationStatusTransition) {
			t.Fatalf("Expire after Accept error = %v, want %v", err, ErrInvalidInvitationStatusTransition)
		}
	})

	t.Run("accept rejects expired invitation", func(t *testing.T) {
		inv, err := validInvitationArgs(t).newInvitation()
		if err != nil {
			t.Fatalf("newInvitation: %v", err)
		}
		if err := inv.MarkDelivered(); err != nil {
			t.Fatalf("MarkDelivered: %v", err)
		}

		if inv.CanAccept(inv.ExpiresAt()) {
			t.Error("CanAccept() at exact expiry must be false")
		}
		if err := inv.Accept(inv.ExpiresAt()); !errors.Is(err, ErrInvitationExpired) {
			t.Fatalf("Accept at expiry error = %v, want %v", err, ErrInvitationExpired)
		}
		if inv.Status() != InvitationStatusDelivered || inv.AcceptedAt() != nil {
			t.Error("failed Accept must not mutate invitation")
		}
	})

	t.Run("revoke lifecycle", func(t *testing.T) {
		inv, err := validInvitationArgs(t).newInvitation()
		if err != nil {
			t.Fatalf("newInvitation: %v", err)
		}

		if err := inv.Revoke(time.Time{}); !errors.Is(err, ErrInvalidInvitationTimestamp) {
			t.Fatalf("Revoke(zero) error = %v, want %v", err, ErrInvalidInvitationTimestamp)
		}
		revokeAt := time.Now().UTC()
		if err := inv.Revoke(revokeAt); err != nil {
			t.Fatalf("Revoke() unexpected error = %v", err)
		}
		if inv.Status() != InvitationStatusRevoked || inv.RevokedAt() == nil || !inv.RevokedAt().Equal(revokeAt) {
			t.Fatalf("unexpected revoked state: status=%q revokedAt=%v", inv.Status(), inv.RevokedAt())
		}
		if err := inv.Accept(revokeAt); !errors.Is(err, ErrInvitationRevoked) {
			t.Fatalf("Accept after Revoke error = %v, want %v", err, ErrInvitationRevoked)
		}
		if err := inv.Revoke(revokeAt); !errors.Is(err, ErrInvalidInvitationStatusTransition) {
			t.Fatalf("second Revoke error = %v, want %v", err, ErrInvalidInvitationStatusTransition)
		}
	})

	t.Run("expire lifecycle and token matching", func(t *testing.T) {
		inv, err := validInvitationArgs(t).newInvitation()
		if err != nil {
			t.Fatalf("newInvitation: %v", err)
		}

		sameHash, _ := NewInvitationTokenHash(testTokenHashValue)
		wrongHash, _ := NewInvitationTokenHash(strings.Repeat("b", 64))
		if !inv.MatchesTokenHash(sameHash) || inv.MatchesTokenHash(wrongHash) || inv.MatchesTokenHash(nil) {
			t.Error("MatchesTokenHash() returned unexpected result")
		}

		if err := inv.Expire(time.Time{}); !errors.Is(err, ErrInvalidInvitationTimestamp) {
			t.Fatalf("Expire(zero) error = %v, want %v", err, ErrInvalidInvitationTimestamp)
		}
		if err := inv.Expire(inv.ExpiresAt().Add(-time.Second)); !errors.Is(err, ErrInvitationNotExpired) {
			t.Fatalf("Expire before expiry error = %v, want %v", err, ErrInvitationNotExpired)
		}
		if err := inv.Expire(inv.ExpiresAt()); err != nil {
			t.Fatalf("Expire at expiry unexpected error = %v", err)
		}
		if inv.Status() != InvitationStatusExpired {
			t.Fatalf("Status() = %q, want EXPIRED", inv.Status())
		}
		if err := inv.Accept(inv.ExpiresAt()); !errors.Is(err, ErrInvitationExpired) {
			t.Fatalf("Accept after Expire error = %v, want %v", err, ErrInvitationExpired)
		}
	})

	t.Run("expired invitation can be reissued", func(t *testing.T) {
		inv, err := validInvitationArgs(t).newInvitation()
		if err != nil {
			t.Fatalf("newInvitation: %v", err)
		}
		if err := inv.Expire(inv.ExpiresAt()); err != nil {
			t.Fatalf("Expire: %v", err)
		}
		newHash, err := NewInvitationTokenHash(strings.Repeat("c", 64))
		if err != nil {
			t.Fatalf("NewInvitationTokenHash: %v", err)
		}
		now := time.Now().UTC()
		if err := inv.ReissueToken(newHash, now.Add(time.Hour), now); err != nil {
			t.Fatalf("ReissueToken: %v", err)
		}
		if !inv.UpdatedAt().Equal(now) {
			t.Fatalf("UpdatedAt() = %v, want reissue timestamp %v", inv.UpdatedAt(), now)
		}
		if inv.Status() != InvitationStatusPending || !inv.MatchesTokenHash(newHash) {
			t.Fatalf("reissued invitation state = (%q, %v), want PENDING and matching token", inv.Status(), inv.MatchesTokenHash(newHash))
		}
	})
}
