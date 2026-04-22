package usecase

import (
	"context"

	"github.com/ducnpdev/godev-kit/services/product/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=./mocks/mock_usecase.go -package=mocks

// ProductUseCase defines the business logic for product operations.
type ProductUseCase interface {
	Create(ctx context.Context, input entity.CreateProductInput) (*entity.Product, error)
	GetByID(ctx context.Context, productID int64) (*entity.Product, error)
	List(ctx context.Context, page, pageSize int32) (*entity.ProductListResult, error)
	Update(ctx context.Context, input entity.UpdateProductInput) (*entity.Product, error)
	Delete(ctx context.Context, productID int64) error
}
