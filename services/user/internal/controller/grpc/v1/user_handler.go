package v1

import (
	"context"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/userv1"
	"github.com/ducnpdev/godev-kit/services/user/internal/entity"
	"github.com/ducnpdev/godev-kit/services/user/internal/usecase"
	"github.com/rs/zerolog"
)

// UserHandler implements the gRPC AuthServiceServer interface.
type UserHandler struct {
	pb.UnimplementedAuthServiceServer
	userUseCase usecase.UserUseCase
	logger      zerolog.Logger
}

// NewUserHandler creates a new gRPC user handler.
func NewUserHandler(userUseCase usecase.UserUseCase, logger zerolog.Logger) *UserHandler {
	return &UserHandler{
		userUseCase: userUseCase,
		logger:      logger,
	}
}

// Register handles user registration via gRPC.
func (h *UserHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	user, err := h.userUseCase.Register(ctx, entity.RegisterInput{
		FullName: req.FullName,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}

	return &pb.RegisterResponse{UserId: user.ID}, nil
}

// Login handles user authentication via gRPC.
func (h *UserHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	tokenPair, user, err := h.userUseCase.Login(ctx, entity.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}

	return &pb.LoginResponse{
		AccessToken:           tokenPair.AccessToken,
		AccessTokenExpiresAt:  tokenPair.AccessTokenExpiresAt.Format(time.RFC3339),
		RefreshToken:          tokenPair.RefreshToken,
		RefreshTokenExpiresAt: tokenPair.RefreshTokenExpiresAt.Format(time.RFC3339),
		User: &pb.UserResponse{
			Id:        user.ID,
			FullName:  user.FullName,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// RefreshToken handles token refresh via gRPC.
func (h *UserHandler) RefreshToken(ctx context.Context, req *pb.RefreshRequest) (*pb.LoginResponse, error) {
	tokenPair, err := h.userUseCase.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}

	return &pb.LoginResponse{
		AccessToken:           tokenPair.AccessToken,
		AccessTokenExpiresAt:  tokenPair.AccessTokenExpiresAt.Format(time.RFC3339),
		RefreshToken:          tokenPair.RefreshToken,
		RefreshTokenExpiresAt: tokenPair.RefreshTokenExpiresAt.Format(time.RFC3339),
	}, nil
}

// GetUserByID retrieves a user by ID via gRPC.
func (h *UserHandler) GetUserByID(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
	user, err := h.userUseCase.GetByID(ctx, req.UserId)
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}

	return &pb.UserResponse{
		Id:        user.ID,
		FullName:  user.FullName,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}, nil
}
