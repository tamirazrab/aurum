package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/auth"
	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/services/user/internal/entity"
	"github.com/ducnpdev/godev-kit/services/user/internal/repo"
	"github.com/rs/zerolog"
)

// UseCase implements the user business logic. It coordinates between
// the repository layer and shared auth utilities.
type UseCase struct {
	userRepo   repo.UserRepo
	jwtSecret  string
	accessTTL  time.Duration
	refreshTTL time.Duration
	logger     zerolog.Logger
}

// New creates a new user UseCase with all required dependencies.
func New(
	userRepo repo.UserRepo,
	jwtSecret string,
	accessTTL, refreshTTL time.Duration,
	logger zerolog.Logger,
) *UseCase {
	return &UseCase{
		userRepo:   userRepo,
		jwtSecret:  jwtSecret,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		logger:     logger,
	}
}

// Register creates a new user after validating that the email is not taken.
func (uc *UseCase) Register(ctx context.Context, input entity.RegisterInput) (*entity.User, error) {
	existing, err := uc.userRepo.GetByEmail(ctx, input.Email)
	if err != nil && !errors.Is(err, errutil.ErrNotFound) {
		return nil, fmt.Errorf("UseCase - Register - userRepo.GetByEmail: %w", err)
	}
	if existing != nil {
		return nil, errutil.Wrap(errutil.ErrAlreadyExists, "email %s is already registered", input.Email)
	}

	passwordHash, err := auth.HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("UseCase - Register - auth.HashPassword: %w", err)
	}

	user, err := uc.userRepo.Create(ctx, entity.User{
		FullName:     input.FullName,
		Email:        input.Email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return nil, fmt.Errorf("UseCase - Register - userRepo.Create: %w", err)
	}

	uc.logger.Info().Int64("user_id", user.ID).Str("email", user.Email).Msg("user registered")

	return user, nil
}

// Login authenticates a user by email/password and returns a JWT token pair.
func (uc *UseCase) Login(ctx context.Context, input entity.LoginInput) (*auth.TokenPair, *entity.User, error) {
	user, err := uc.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, nil, errutil.Wrap(errutil.ErrUnauthorized, "invalid email or password")
	}

	if err := auth.CheckPasswordHash(input.Password, user.PasswordHash); err != nil {
		return nil, nil, errutil.Wrap(errutil.ErrUnauthorized, "invalid email or password")
	}

	tokenPair, err := auth.GenerateTokenPair(uc.jwtSecret, user.ID, "user", uc.accessTTL, uc.refreshTTL)
	if err != nil {
		return nil, nil, fmt.Errorf("UseCase - Login - auth.GenerateTokenPair: %w", err)
	}

	uc.logger.Info().Int64("user_id", user.ID).Msg("user logged in")

	return tokenPair, user, nil
}

// RefreshToken validates a refresh token and issues a new token pair.
func (uc *UseCase) RefreshToken(ctx context.Context, refreshToken string) (*auth.TokenPair, error) {
	claims, err := auth.ParseAndValidateToken(uc.jwtSecret, refreshToken)
	if err != nil {
		return nil, errutil.Wrap(errutil.ErrUnauthorized, "invalid refresh token")
	}

	_, err = uc.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, errutil.Wrap(errutil.ErrUnauthorized, "user no longer exists")
	}

	tokenPair, err := auth.GenerateTokenPair(uc.jwtSecret, claims.UserID, claims.Role, uc.accessTTL, uc.refreshTTL)
	if err != nil {
		return nil, fmt.Errorf("UseCase - RefreshToken - auth.GenerateTokenPair: %w", err)
	}

	return tokenPair, nil
}

// GetByID retrieves a user by their unique ID.
func (uc *UseCase) GetByID(ctx context.Context, userID int64) (*entity.User, error) {
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("UseCase - GetByID - userRepo.GetByID: %w", err)
	}

	return user, nil
}
