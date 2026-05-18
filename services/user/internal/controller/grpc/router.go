package grpc

import (
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/userv1"
	v1 "github.com/ducnpdev/godev-kit/services/user/internal/controller/grpc/v1"
	"github.com/ducnpdev/godev-kit/services/user/internal/usecase"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// NewRouter registers all gRPC service handlers on the given server.
func NewRouter(server *grpc.Server, userUseCase usecase.UserUseCase, logger zerolog.Logger) {
	userHandler := v1.NewUserHandler(userUseCase, logger)
	pb.RegisterAuthServiceServer(server, userHandler)
	reflection.Register(server)
}
