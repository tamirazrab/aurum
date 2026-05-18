package product

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/services/product/internal/entity"
	"github.com/rs/zerolog"
)

type mockProductRepo struct {
	createFn  func(ctx context.Context, p entity.Product) (*entity.Product, error)
	getByIDFn func(ctx context.Context, id int64) (*entity.Product, error)
	listFn    func(ctx context.Context, offset, limit int) ([]entity.Product, int64, error)
	updateFn  func(ctx context.Context, p entity.Product) (*entity.Product, error)
	deleteFn  func(ctx context.Context, id int64) error
}

func (m *mockProductRepo) Create(ctx context.Context, p entity.Product) (*entity.Product, error) {
	return m.createFn(ctx, p)
}

func (m *mockProductRepo) GetByID(ctx context.Context, id int64) (*entity.Product, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockProductRepo) List(ctx context.Context, offset, limit int) ([]entity.Product, int64, error) {
	return m.listFn(ctx, offset, limit)
}

func (m *mockProductRepo) Update(ctx context.Context, p entity.Product) (*entity.Product, error) {
	return m.updateFn(ctx, p)
}

func (m *mockProductRepo) Delete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

func (m *mockProductRepo) DecrementStock(ctx context.Context, productID int64, quantity int32) error {
	return nil
}

type mockProductCache struct {
	store map[int64]*entity.Product
}

func newMockCache() *mockProductCache {
	return &mockProductCache{store: make(map[int64]*entity.Product)}
}

func (m *mockProductCache) Get(_ context.Context, productID int64) (*entity.Product, error) {
	p, ok := m.store[productID]
	if !ok {
		return nil, errors.New("cache miss")
	}
	return p, nil
}

func (m *mockProductCache) Set(_ context.Context, product *entity.Product, _ time.Duration) error {
	m.store[product.ID] = product
	return nil
}

func (m *mockProductCache) Invalidate(_ context.Context, productID int64) error {
	delete(m.store, productID)
	return nil
}

func (m *mockProductCache) InvalidateList(_ context.Context) error {
	return nil
}

func TestCreate_Success(t *testing.T) {
	repo := &mockProductRepo{
		createFn: func(_ context.Context, p entity.Product) (*entity.Product, error) {
			return &entity.Product{ID: 1, Name: p.Name, Price: p.Price, Stock: p.Stock}, nil
		},
	}
	cache := newMockCache()
	uc := New(repo, cache, zerolog.Nop())

	product, err := uc.Create(context.Background(), entity.CreateProductInput{
		Name: "Widget", Price: 9.99, Stock: 100,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if product.ID != 1 || product.Name != "Widget" {
		t.Fatalf("unexpected product: %+v", product)
	}
}

func TestGetByID_CacheHit(t *testing.T) {
	repo := &mockProductRepo{
		getByIDFn: func(_ context.Context, _ int64) (*entity.Product, error) {
			t.Fatal("repo should not be called on cache hit")
			return nil, nil
		},
	}
	cache := newMockCache()
	cache.store[1] = &entity.Product{ID: 1, Name: "Cached"}
	uc := New(repo, cache, zerolog.Nop())

	product, err := uc.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if product.Name != "Cached" {
		t.Fatalf("expected cached product, got: %+v", product)
	}
}

func TestGetByID_CacheMiss(t *testing.T) {
	repo := &mockProductRepo{
		getByIDFn: func(_ context.Context, id int64) (*entity.Product, error) {
			return &entity.Product{ID: id, Name: "FromDB"}, nil
		},
	}
	cache := newMockCache()
	uc := New(repo, cache, zerolog.Nop())

	product, err := uc.GetByID(context.Background(), 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if product.Name != "FromDB" {
		t.Fatalf("expected DB product, got: %+v", product)
	}
	if _, ok := cache.store[42]; !ok {
		t.Fatal("product should have been cached after miss")
	}
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &mockProductRepo{
		getByIDFn: func(_ context.Context, _ int64) (*entity.Product, error) {
			return nil, errutil.Wrap(errutil.ErrNotFound, "product 999")
		},
	}
	cache := newMockCache()
	uc := New(repo, cache, zerolog.Nop())

	_, err := uc.GetByID(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error for non-existent product")
	}
	if !errors.Is(err, errutil.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

func TestList_Pagination(t *testing.T) {
	repo := &mockProductRepo{
		listFn: func(_ context.Context, offset, limit int) ([]entity.Product, int64, error) {
			return []entity.Product{{ID: 1}}, 30, nil
		},
	}
	cache := newMockCache()
	uc := New(repo, cache, zerolog.Nop())

	result, err := uc.List(context.Background(), 2, 15)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Page != 2 || result.TotalPages != 2 || result.TotalCount != 30 {
		t.Fatalf("unexpected pagination: %+v", result)
	}
}

func TestDelete_Success(t *testing.T) {
	deleted := false
	repo := &mockProductRepo{
		deleteFn: func(_ context.Context, _ int64) error {
			deleted = true
			return nil
		},
	}
	cache := newMockCache()
	cache.store[1] = &entity.Product{ID: 1}
	uc := New(repo, cache, zerolog.Nop())

	if err := uc.Delete(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deleted {
		t.Fatal("repo.Delete was not called")
	}
	if _, ok := cache.store[1]; ok {
		t.Fatal("cache should have been invalidated")
	}
}
