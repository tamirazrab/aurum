package grpc

import (
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/productv1"
	v1 "github.com/ducnpdev/godev-kit/services/product/internal/controller/grpc/v1"
	"github.com/ducnpdev/godev-kit/services/product/internal/usecase"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func NewRouter(server *grpc.Server, productUseCase usecase.ProductUseCase, logger zerolog.Logger) {
	handler := v1.NewProductHandler(productUseCase, logger)
	pb.RegisterProductServiceServer(server, handler)
	reflection.Register(server)
}
