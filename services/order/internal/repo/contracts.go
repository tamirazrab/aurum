package repo

import (
	"context"

	"github.com/ducnpdev/godev-kit/services/order/internal/entity"
	"github.com/jackc/pgx/v5"
)

//go:generate mockgen -source=contracts.go -destination=./mocks/mock_repo.go -package=mocks

// TxManager abstracts database transaction lifecycle so the usecase layer
// does not depend on pgxpool or any concrete driver.
type TxManager interface {
	RunInTx(ctx context.Context, fn func(tx pgx.Tx) error) error
}

// OrderRepo defines data access for orders.
type OrderRepo interface {
	CreateWithTx(ctx context.Context, tx pgx.Tx, order entity.Order, items []entity.OrderItem) (*entity.Order, error)
	GetByID(ctx context.Context, orderID int64) (*entity.Order, error)
	ListByUserID(ctx context.Context, userID int64, offset, limit int) ([]entity.Order, int64, error)
	UpdateStatus(ctx context.Context, orderID int64, status entity.OrderStatus) error
}

// OutboxRepo defines data access for the transactional outbox.
type OutboxRepo interface {
	InsertWithTx(ctx context.Context, tx pgx.Tx, event entity.OutboxEvent) error
}

// ProductServiceClient abstracts the gRPC call to the product service for stock checks.
type ProductServiceClient interface {
	GetProduct(ctx context.Context, productID int64) (*ProductInfo, error)
}

// ProductInfo is a lightweight view of a product returned by the product service.
type ProductInfo struct {
	ID    int64
	Name  string
	Price float64
	Stock int32
}
