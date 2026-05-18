package product

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/services/product/internal/entity"
	"github.com/ducnpdev/godev-kit/services/product/internal/repo"
	"github.com/rs/zerolog"
)

const (
	productCacheTTL = 10 * time.Minute
)

// UseCase implements product business logic with a cache-aside pattern.
// Reads check the Redis cache first; writes invalidate the cache.
type UseCase struct {
	productRepo  repo.ProductRepo
	productCache repo.ProductCacheRepo
	logger       zerolog.Logger
}

// New creates a new product UseCase.
func New(productRepo repo.ProductRepo, productCache repo.ProductCacheRepo, logger zerolog.Logger) *UseCase {
	return &UseCase{
		productRepo:  productRepo,
		productCache: productCache,
		logger:       logger,
	}
}

// Create inserts a new product and invalidates the list cache.
func (uc *UseCase) Create(ctx context.Context, input entity.CreateProductInput) (*entity.Product, error) {
	product, err := uc.productRepo.Create(ctx, entity.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
	})
	if err != nil {
		return nil, fmt.Errorf("UseCase - Create - productRepo.Create: %w", err)
	}

	_ = uc.productCache.InvalidateList(ctx)
	uc.logger.Info().Int64("product_id", product.ID).Msg("product created")

	return product, nil
}

// GetByID retrieves a product, checking the Redis cache first.
func (uc *UseCase) GetByID(ctx context.Context, productID int64) (*entity.Product, error) {
	cached, err := uc.productCache.Get(ctx, productID)
	if err == nil && cached != nil {
		uc.logger.Debug().Int64("product_id", productID).Msg("cache hit")
		return cached, nil
	}

	product, err := uc.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("UseCase - GetByID - productRepo.GetByID: %w", err)
	}

	_ = uc.productCache.Set(ctx, product, productCacheTTL)

	return product, nil
}

// List returns a paginated list of products.
func (uc *UseCase) List(ctx context.Context, page, pageSize int32) (*entity.ProductListResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 15
	}

	offset := (page - 1) * pageSize

	products, totalCount, err := uc.productRepo.List(ctx, int(offset), int(pageSize))
	if err != nil {
		return nil, fmt.Errorf("UseCase - List - productRepo.List: %w", err)
	}

	totalPages := int32(math.Ceil(float64(totalCount) / float64(pageSize)))

	return &entity.ProductListResult{
		Products:   products,
		TotalCount: totalCount,
		Page:       page,
		TotalPages: totalPages,
	}, nil
}

// Update modifies a product and invalidates the cache.
func (uc *UseCase) Update(ctx context.Context, input entity.UpdateProductInput) (*entity.Product, error) {
	existing, err := uc.productRepo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errutil.Wrap(errutil.ErrNotFound, "product %d", input.ID)
	}

	product, err := uc.productRepo.Update(ctx, entity.Product{
		ID:          input.ID,
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
	})
	if err != nil {
		return nil, fmt.Errorf("UseCase - Update - productRepo.Update: %w", err)
	}

	_ = uc.productCache.Invalidate(ctx, input.ID)
	_ = uc.productCache.InvalidateList(ctx)
	uc.logger.Info().Int64("product_id", product.ID).Msg("product updated")

	return product, nil
}

// Delete removes a product and invalidates the cache.
func (uc *UseCase) Delete(ctx context.Context, productID int64) error {
	if err := uc.productRepo.Delete(ctx, productID); err != nil {
		return fmt.Errorf("UseCase - Delete - productRepo.Delete: %w", err)
	}

	_ = uc.productCache.Invalidate(ctx, productID)
	_ = uc.productCache.InvalidateList(ctx)
	uc.logger.Info().Int64("product_id", productID).Msg("product deleted")

	return nil
}
