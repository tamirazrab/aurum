package repo

import (
	"context"
	"time"

	"github.com/ducnpdev/godev-kit/services/product/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=./mocks/mock_repo.go -package=mocks

// ProductRepo defines data access for product persistence.
type ProductRepo interface {
	Create(ctx context.Context, product entity.Product) (*entity.Product, error)
	GetByID(ctx context.Context, id int64) (*entity.Product, error)
	List(ctx context.Context, offset, limit int) ([]entity.Product, int64, error)
	Update(ctx context.Context, product entity.Product) (*entity.Product, error)
	Delete(ctx context.Context, id int64) error
	DecrementStock(ctx context.Context, productID int64, quantity int32) error
}

// ProductCacheRepo defines the caching interface for products (Redis).
type ProductCacheRepo interface {
	Get(ctx context.Context, productID int64) (*entity.Product, error)
	Set(ctx context.Context, product *entity.Product, ttl time.Duration) error
	Invalidate(ctx context.Context, productID int64) error
	InvalidateList(ctx context.Context) error
}
