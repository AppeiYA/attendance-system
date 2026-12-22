package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
)

func TestInvitationHandlerMarksDeliveredAfterSuccessfulSend(t *testing.T) {
	sender := &testInvitationEmailSender{}
	status := &testInvitationDeliveryStatus{current: true}
	handler, err := NewInvitationHandler(sender, status, nil)
	if err != nil {
		t.Fatalf("NewInvitationHandler: %v", err)
	}

	task := validInvitationTask()
	if err := handler.handleInvitation(context.Background(), task); err != nil {
		t.Fatalf("handleInvitation: %v", err)
	}
	if sender.calls != 1 || status.delivered != 1 || status.failed != 0 {
		t.Fatalf("sender calls=%d, delivered=%d, failed=%d; want 1, 1, 0",
			sender.calls, status.delivered, status.failed)
	}
	if status.lastTenantID != task.TenantID || status.lastInvitationID != task.InvitationID ||
		status.lastTokenHash != task.TokenHash {
		t.Fatalf("delivery status identifiers = (%q, %q, %q), want task identifiers",
			status.lastTenantID, status.lastInvitationID, status.lastTokenHash)
	}
}

func TestInvitationHandlerSkipsSupersededTask(t *testing.T) {
	sender := &testInvitationEmailSender{}
	status := &testInvitationDeliveryStatus{current: false}
	handler, err := NewInvitationHandler(sender, status, nil)
	if err != nil {
		t.Fatalf("NewInvitationHandler: %v", err)
	}

	if err := handler.handleInvitation(context.Background(), validInvitationTask()); err != nil {
		t.Fatalf("handleInvitation: %v", err)
	}
	if sender.calls != 0 || status.delivered != 0 {
		t.Fatalf("sender calls=%d, delivered=%d; want both 0", sender.calls, status.delivered)
	}
}

func TestInvitationHandlerMarksExpiredTask(t *testing.T) {
	sender := &testInvitationEmailSender{}
	status := &testInvitationDeliveryStatus{current: true}
	handler, err := NewInvitationHandler(sender, status, nil)
	if err != nil {
		t.Fatalf("NewInvitationHandler: %v", err)
	}

	task := validInvitationTask()
	task.ExpiresAt = time.Now().UTC().Add(-time.Minute)
	if err := handler.handleInvitation(context.Background(), task); err != nil {
		t.Fatalf("handleInvitation: %v", err)
	}
	if sender.calls != 0 || status.expired != 1 {
		t.Fatalf("sender calls=%d, expired=%d; want 0, 1", sender.calls, status.expired)
	}
}

func TestInvitationHandlerReturnsSendErrorWithoutFinalAttemptMetadata(t *testing.T) {
	sendErr := errors.New("provider unavailable")
	sender := &testInvitationEmailSender{err: sendErr}
	status := &testInvitationDeliveryStatus{current: true}
	handler, err := NewInvitationHandler(sender, status, nil)
	if err != nil {
		t.Fatalf("NewInvitationHandler: %v", err)
	}

	err = handler.handleInvitation(context.Background(), validInvitationTask())
	if err == nil || !errors.Is(err, sendErr) {
		t.Fatalf("handleInvitation error = %v, want wrapped send error", err)
	}
	if status.failed != 0 {
		t.Fatalf("failed status calls = %d, want 0 without retry metadata", status.failed)
	}
}

func validInvitationTask() employeeout.InvitationTask {
	return employeeout.InvitationTask{
		InvitationID: "inv-1",
		TenantID:     "tenant-1",
		TokenHash:    "hash-1",
		To:           "employee@example.com",
		ActionURL:    "https://example.com/accept?token=raw",
		ExpiresAt:    time.Now().UTC().Add(time.Hour),
	}
}

type testInvitationEmailSender struct {
	calls int
	err   error
}

func (s *testInvitationEmailSender) SendInvitationEmail(context.Context, string, string, time.Time) error {
	s.calls++
	return s.err
}

type testInvitationDeliveryStatus struct {
	current          bool
	delivered        int
	failed           int
	expired          int
	lastTenantID     string
	lastInvitationID string
	lastTokenHash    string
}

var _ employeein.InvitationDeliveryStatusUseCase = (*testInvitationDeliveryStatus)(nil)

func (s *testInvitationDeliveryStatus) IsCurrentAttempt(context.Context, string, string, string) (bool, error) {
	return s.current, nil
}

func (s *testInvitationDeliveryStatus) MarkDelivered(_ context.Context, tenantID, invitationID, tokenHash string) error {
	s.delivered++
	s.lastTenantID = tenantID
	s.lastInvitationID = invitationID
	s.lastTokenHash = tokenHash
	return nil
}

func (s *testInvitationDeliveryStatus) MarkFailed(context.Context, string, string, string) error {
	s.failed++
	return nil
}

func (s *testInvitationDeliveryStatus) MarkExpired(context.Context, string, string, string, time.Time) error {
	s.expired++
	return nil
}
