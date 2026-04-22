package grpc

import (
	v1 "github.com/ducnpdev/godev-kit/services/payment/internal/controller/grpc/v1"
	"github.com/ducnpdev/godev-kit/services/payment/internal/usecase"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/paymentv1"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func NewRouter(server *grpc.Server, paymentUseCase usecase.PaymentUseCase, logger zerolog.Logger) {
	handler := v1.NewPaymentHandler(paymentUseCase, logger)
	pb.RegisterPaymentServiceServer(server, handler)
	reflection.Register(server)
}
