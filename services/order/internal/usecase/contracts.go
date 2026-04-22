package usecase

import (
	"context"

	"github.com/ducnpdev/godev-kit/services/order/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=./mocks/mock_usecase.go -package=mocks

// OrderCommandHandler handles write operations that mutate order state.
// Separating commands from queries (CQRS) allows independent scaling
// of read and write paths in the future.
type OrderCommandHandler interface {
	CreateOrder(ctx context.Context, input entity.CreateOrderInput) (*entity.Order, error)
	UpdateOrderStatus(ctx context.Context, orderID int64, status entity.OrderStatus) error
}

// OrderQueryHandler handles read-only operations.
type OrderQueryHandler interface {
	GetOrderByID(ctx context.Context, orderID, userID int64) (*entity.Order, error)
	ListOrdersByUser(ctx context.Context, userID int64, page, pageSize int32) (*entity.OrderListResult, error)
}

// OrderUseCase composes both command and query handlers for convenience
// when a consumer needs both (e.g. the gRPC handler).
type OrderUseCase interface {
	OrderCommandHandler
	OrderQueryHandler
}
