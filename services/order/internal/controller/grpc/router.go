package grpc

import (
	v1 "github.com/ducnpdev/godev-kit/services/order/internal/controller/grpc/v1"
	"github.com/ducnpdev/godev-kit/services/order/internal/usecase"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/orderv1"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func NewRouter(server *grpc.Server, orderUseCase usecase.OrderUseCase, logger zerolog.Logger) {
	handler := v1.NewOrderHandler(orderUseCase, logger)
	pb.RegisterOrderServiceServer(server, handler)
	reflection.Register(server)
}
