package usecase

import (
	"context"
	"time"

	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
)

type cleanupUsecase struct {
	d *deps
}

func (u *cleanupUsecase) Execute(ctx context.Context) (int64, error) {
	before := time.Now().UTC().Add(-u.d.cfg.CleanupRetention)

	verificationDeleted, err := u.d.VerificationTokens.DeleteOlderThan(ctx, before)
	if err != nil {
		return 0, err
	}
	resetDeleted, err := u.d.PasswordResetTokens.DeleteOlderThan(ctx, before)
	if err != nil {
		return 0, err
	}
	return verificationDeleted + resetDeleted, nil
}

var _ identityin.CleanupUseCase = (*cleanupUsecase)(nil)
