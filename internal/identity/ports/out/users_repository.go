package identityout

import (
	"context"

	"github.com/AppeiYA/attendance-system/internal/identity/domain"
)

// UsersRepository persists the global user aggregate.
type UsersRepository interface {
	SaveUser(ctx context.Context, user *domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
	UpdateUserPassword(ctx context.Context, user *domain.User) error
	SetEmailVerified(ctx context.Context, userID string) error
}