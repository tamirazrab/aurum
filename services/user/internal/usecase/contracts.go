package usecase

import (
	"context"

	"github.com/ducnpdev/godev-kit/pkg/auth"
	"github.com/ducnpdev/godev-kit/services/user/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=./mocks/mock_usecase.go -package=mocks

// UserUseCase defines the business logic interface for user operations.
type UserUseCase interface {
	Register(ctx context.Context, input entity.RegisterInput) (*entity.User, error)
	Login(ctx context.Context, input entity.LoginInput) (*auth.TokenPair, *entity.User, error)
	RefreshToken(ctx context.Context, refreshToken string) (*auth.TokenPair, error)
	GetByID(ctx context.Context, userID int64) (*entity.User, error)
}
