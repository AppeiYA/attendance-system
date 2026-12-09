package usecase

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
)

type passwordResetTokenStore struct {
	identityout.TokenRepository
	tokens map[string]*identitydomain.OneTimeToken
}

func (s *passwordResetTokenStore) Create(_ context.Context, token *identitydomain.OneTimeToken) error {
	s.tokens[token.TokenHash()] = token
	return nil
}

func (s *passwordResetTokenStore) CountCreatedSince(_ context.Context, userID string, since time.Time) (int, error) {
	count := 0
	for _, token := range s.tokens {
		if token.UserID() == userID && !token.CreatedAt().Before(since) {
			count++
		}
	}
	return count, nil
}

func (s *passwordResetTokenStore) GetLatestActiveForUser(
	_ context.Context,
	userID string,
	now time.Time,
) (*identitydomain.OneTimeToken, error) {
	var latest *identitydomain.OneTimeToken
	for _, token := range s.tokens {
		if token.UserID() == userID && token.IsActive(now) &&
			(latest == nil || token.CreatedAt().After(latest.CreatedAt())) {
			latest = token
		}
	}
	if latest == nil {
		return nil, identityout.ErrTokenNotFound
	}
	return latest, nil
}

func (s *passwordResetTokenStore) InvalidateActiveForUserExcept(
	_ context.Context,
	userID, exceptHash string,
	at time.Time,
) error {
	for hash, token := range s.tokens {
		if token.UserID() == userID && hash != exceptHash && token.IsActive(at) {
			if err := token.MarkUsed(at); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *passwordResetTokenStore) DeleteByTokenHash(_ context.Context, tokenHash string) error {
	delete(s.tokens, tokenHash)
	return nil
}

type directTransactionManager struct{}

type testEmailQueue struct {
	tasks []queuedEmail
	err   error
}

type queuedEmail struct {
	emailType identityout.EmailType
	message   identityout.EmailMessage
}

func (q *testEmailQueue) Enqueue(
	_ context.Context,
	emailType identityout.EmailType,
	message identityout.EmailMessage,
) error {
	if q.err != nil {
		return q.err
	}
	q.tasks = append(q.tasks, queuedEmail{emailType: emailType, message: message})
	return nil
}

func (directTransactionManager) WithinGlobalTransaction(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	return fn(ctx)
}

func TestForgotPassword_QueueFailurePreservesExistingTokenAndAllowsRetry(t *testing.T) {
	user := makeTestUser(t, true, true)
	now := time.Now().UTC()
	oldToken, err := identitydomain.NewOneTimeToken(
		"prt-existing",
		user.ID(),
		"hash:old-token",
		now.Add(-time.Hour),
		time.Hour*24,
	)
	if err != nil {
		t.Fatalf("NewOneTimeToken: %v", err)
	}

	tokens := &passwordResetTokenStore{
		tokens: map[string]*identitydomain.OneTimeToken{
			oldToken.TokenHash(): oldToken,
		},
	}
	u := &forgotPasswordUsecase{d: &deps{
		cfg: Config{
			PasswordResetTokenTTL:        time.Hour,
			PasswordResetRequestCooldown: time.Minute,
			PasswordResetMaxPerHour:      5,
		},
		Dependencies: Dependencies{
			Users: &stubUsersRepo{
				getByEmail: func(context.Context, string) (*identitydomain.User, error) {
					return user, nil
				},
			},
			PasswordResetTokens: tokens,
			OpaqueTokens:        &stubOpaqueTokens{token: "new-reset-token"},
			IDs:                 &stubIDGen{id: "prt-new"},
			Transactions:        directTransactionManager{},
			Logger:              slog.New(slog.NewTextHandler(io.Discard, nil)),
		},
	}}

	req := identityin.ForgotPasswordRequest{Email: "user@example.com"}
	if err := u.Execute(context.Background(), req); err != nil {
		t.Fatalf("Execute after queue failure: %v", err)
	}
	if !oldToken.IsActive(time.Now().UTC()) {
		t.Fatal("queue failure must preserve the previous active reset token")
	}
	if _, exists := tokens.tokens["hash:new-reset-token"]; exists {
		t.Fatal("unqueued reset token should be deleted so cooldown does not block retry")
	}

	queue := &testEmailQueue{}
	u.d.EmailEnqueuer = queue
	if err := u.Execute(context.Background(), req); err != nil {
		t.Fatalf("Execute retry: %v", err)
	}
	if len(queue.tasks) != 1 {
		t.Fatalf("queued %d email tasks, want 1", len(queue.tasks))
	}
	task := queue.tasks[0]
	if task.emailType != identityout.EmailTypePasswordReset || task.message.Token != "new-reset-token" {
		t.Fatalf("unexpected queued task: %+v", task)
	}
	newToken, exists := tokens.tokens["hash:new-reset-token"]
	if !exists || !newToken.IsActive(time.Now().UTC()) {
		t.Fatal("successful retry should retain the newly delivered token")
	}
	if oldToken.IsActive(time.Now().UTC()) {
		t.Fatal("successful delivery should invalidate the previous token")
	}
}

type refreshUserRepo struct {
	identityout.UsersRepository
	user *identitydomain.User
}

func (r *refreshUserRepo) GetUserByID(context.Context, string) (*identitydomain.User, error) {
	return r.user, nil
}

type refreshSessionRepo struct {
	identityout.RefreshSessionRepository
	session *identityout.RefreshSession
	revoked []string
}

func (r *refreshSessionRepo) Rotate(context.Context, string, string) (*identityout.RefreshSession, error) {
	return r.session, nil
}

func (r *refreshSessionRepo) Revoke(_ context.Context, tokenHash string) error {
	r.revoked = append(r.revoked, tokenHash)
	return nil
}

func TestRefresh_RejectsSessionWithStaleAuthVersion(t *testing.T) {
	user := makeTestUser(t, true, true)
	passwordHash, err := identitydomain.NewPasswordHash("$2a$04$newpasswordhash")
	if err != nil {
		t.Fatalf("NewPasswordHash: %v", err)
	}
	if err := user.ChangePassword(passwordHash); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}

	sessions := &refreshSessionRepo{
		session: &identityout.RefreshSession{
			UserID:      user.ID(),
			SessionID:   "ses-old",
			AuthVersion: 0,
		},
	}
	u := &refreshUsecase{d: &deps{Dependencies: Dependencies{
		Users:        &refreshUserRepo{user: user},
		Sessions:     sessions,
		OpaqueTokens: &stubOpaqueTokens{token: "fresh-token"},
	}}}

	_, err = u.Execute(context.Background(), identityin.RefreshRequest{RefreshToken: "old-token"})
	if !errors.Is(err, identityout.ErrRefreshSessionRevoked) {
		t.Fatalf("expected ErrRefreshSessionRevoked, got %v", err)
	}
	if len(sessions.revoked) != 1 || sessions.revoked[0] != "hash:fresh-token" {
		t.Fatalf("expected newly rotated session to be revoked, got %v", sessions.revoked)
	}
}
