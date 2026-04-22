package v1

import (
	userv1 "github.com/ducnpdev/godev-kit/proto/gen/go/userv1"
	productv1 "github.com/ducnpdev/godev-kit/proto/gen/go/productv1"
	orderv1 "github.com/ducnpdev/godev-kit/proto/gen/go/orderv1"
	paymentv1 "github.com/ducnpdev/godev-kit/proto/gen/go/paymentv1"
	"github.com/rs/zerolog"
)

// Controller aggregates all v1 HTTP handlers. Each handler translates
// an HTTP request into a gRPC call to the appropriate backend service.
type Controller struct {
	userClient    userv1.AuthServiceClient
	productClient productv1.ProductServiceClient
	orderClient   orderv1.OrderServiceClient
	paymentClient paymentv1.PaymentServiceClient
	logger        zerolog.Logger
}

// NewController creates a new v1 Controller with all gRPC clients.
func NewController(
	userClient userv1.AuthServiceClient,
	productClient productv1.ProductServiceClient,
	orderClient orderv1.OrderServiceClient,
	paymentClient paymentv1.PaymentServiceClient,
	logger zerolog.Logger,
) *Controller {
	return &Controller{
		userClient:    userClient,
		productClient: productClient,
		orderClient:   orderClient,
		paymentClient: paymentClient,
		logger:        logger,
	}
}
