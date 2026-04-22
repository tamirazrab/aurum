package repo

import (
	"context"

	"github.com/ducnpdev/godev-kit/services/user/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=./mocks/mock_repo.go -package=mocks

// UserRepo defines the data access interface for user persistence.
type UserRepo interface {
	Create(ctx context.Context, user entity.User) (*entity.User, error)
	GetByID(ctx context.Context, id int64) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
}
