package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/hibiken/asynq"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
)

type capturedEmail struct {
	emailType string
	to        string
	actionURL string
	expiresAt time.Time
}

type capturingSender struct {
	messages []capturedEmail
	err      error
}

func (s *capturingSender) SendVerificationEmail(
	_ context.Context,
	to, actionURL string,
	expiresAt time.Time,
) error {
	s.messages = append(s.messages, capturedEmail{"verification", to, actionURL, expiresAt})
	return s.err
}

func (s *capturingSender) SendPasswordResetEmail(
	_ context.Context,
	to, actionURL string,
	expiresAt time.Time,
) error {
	s.messages = append(s.messages, capturedEmail{"password_reset", to, actionURL, expiresAt})
	return s.err
}

func TestEmailHandlerPassesExpiryAndDoesNotLogSecrets(t *testing.T) {
	var logs bytes.Buffer
	sender := &capturingSender{}
	handler, err := NewEmailHandler(sender, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatalf("NewEmailHandler: %v", err)
	}
	mux := asynq_.NewMux()
	handler.Register(mux)

	expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	actionURL := "https://attendance.example/verify-email?token=verification-secret"
	payload, err := json.Marshal(identityout.EmailTask{
		To:        "person@example.com",
		ActionURL: actionURL,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		t.Fatal(err)
	}

	task := asynq.NewTask(verificationTask.TypeName(), payload)
	if err := mux.Handler().ProcessTask(context.Background(), task); err != nil {
		t.Fatalf("ProcessTask: %v", err)
	}
	if len(sender.messages) != 1 {
		t.Fatalf("delivered %d emails, want 1", len(sender.messages))
	}
	if sender.messages[0].actionURL != actionURL {
		t.Fatalf("action URL = %q, want %q", sender.messages[0].actionURL, actionURL)
	}
	if !sender.messages[0].expiresAt.Equal(expiresAt) {
		t.Fatalf("expiry = %v, want %v", sender.messages[0].expiresAt, expiresAt)
	}
	if strings.Contains(logs.String(), "person@example.com") ||
		strings.Contains(logs.String(), "verification-secret") {
		t.Fatalf("handler logs contain email recipient or token: %s", logs.String())
	}
}

func TestEmailHandlerReturnsProviderFailureForAsynqRetry(t *testing.T) {
	handler, err := NewEmailHandler(
		&capturingSender{err: errors.New("provider unavailable")},
		slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
	)
	if err != nil {
		t.Fatalf("NewEmailHandler: %v", err)
	}
	mux := asynq_.NewMux()
	handler.Register(mux)

	payload, err := json.Marshal(identityout.EmailTask{
		To:        "person@example.com",
		ActionURL: "https://attendance.example/reset-password?token=reset-secret",
		ExpiresAt: time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	err = mux.Handler().ProcessTask(
		context.Background(),
		asynq.NewTask(passwordResetTask.TypeName(), payload),
	)
	if err == nil || !strings.Contains(err.Error(), "provider unavailable") {
		t.Fatalf("ProcessTask error = %v, want provider failure", err)
	}
	if errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("ProcessTask error = %v, should be retryable", err)
	}
}

func TestEmailHandlerSkipsExpiredTasks(t *testing.T) {
	sender := &capturingSender{}
	handler, err := NewEmailHandler(sender, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	if err != nil {
		t.Fatalf("NewEmailHandler: %v", err)
	}
	mux := asynq_.NewMux()
	handler.Register(mux)

	payload, err := json.Marshal(identityout.EmailTask{
		To:        "person@example.com",
		ActionURL: "https://attendance.example/verify-email?token=expired-secret",
		ExpiresAt: time.Now().Add(-time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}

	task := asynq.NewTask(verificationTask.TypeName(), payload)
	if err := mux.Handler().ProcessTask(context.Background(), task); err != nil {
		t.Fatalf("ProcessTask: %v", err)
	}
	if len(sender.messages) != 0 {
		t.Fatalf("delivered %d expired emails, want none", len(sender.messages))
	}
}
