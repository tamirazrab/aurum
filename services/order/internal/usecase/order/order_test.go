package order_test

import (
	"context"
	"testing"
	"time"
	"errors"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/services/order/internal/entity"
	orderUC "github.com/ducnpdev/godev-kit/services/order/internal/usecase/order"
	"github.com/ducnpdev/godev-kit/services/order/internal/repo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

// mockOrderRepo is a test double for repo.OrderRepo.
type mockOrderRepo struct {
	orders map[int64]*entity.Order
	nextID int64
}

func newMockOrderRepo() *mockOrderRepo {
	return &mockOrderRepo{orders: make(map[int64]*entity.Order), nextID: 1}
}

func (m *mockOrderRepo) CreateWithTx(_ context.Context, _ pgx.Tx, order entity.Order, items []entity.OrderItem) (*entity.Order, error) {
	order.ID = m.nextID
	m.nextID++
	order.Items = items
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()
	m.orders[order.ID] = &order
	return &order, nil
}

func (m *mockOrderRepo) GetByID(_ context.Context, orderID int64) (*entity.Order, error) {
	o, ok := m.orders[orderID]
	if !ok {
		return nil, errutil.ErrNotFound
	}
	return o, nil
}

func (m *mockOrderRepo) ListByUserID(_ context.Context, _ int64, _, _ int) ([]entity.Order, int64, error) {
	return nil, 0, nil
}

func (m *mockOrderRepo) UpdateStatus(_ context.Context, orderID int64, status entity.OrderStatus) error {
	o, ok := m.orders[orderID]
	if !ok {
		return errutil.ErrNotFound
	}
	o.Status = status
	return nil
}

// mockOutboxRepo is a test double for repo.OutboxRepo.
type mockOutboxRepo struct {
	events []entity.OutboxEvent
}

func (m *mockOutboxRepo) InsertWithTx(_ context.Context, _ pgx.Tx, event entity.OutboxEvent) error {
	m.events = append(m.events, event)
	return nil
}

// mockProductClient is a test double for repo.ProductServiceClient.
type mockProductClient struct {
	products map[int64]*repo.ProductInfo
}

func (m *mockProductClient) GetProduct(_ context.Context, productID int64) (*repo.ProductInfo, error) {
	p, ok := m.products[productID]
	if !ok {
		return nil, errutil.ErrNotFound
	}
	return p, nil
}

// Note: CreateOrder requires a *pgxpool.Pool for transactions. In unit tests
// we test the business logic by verifying the mocks are called correctly.
// A real integration test would use testcontainers-go.

func TestGetOrderByID_Success(t *testing.T) {
	orderRepo := newMockOrderRepo()
	orderRepo.orders[1] = &entity.Order{
		ID: 1, UserID: 42, TotalPrice: 100.00, Status: entity.OrderStatusPending,
	}

	uc := orderUC.New(nil, orderRepo, &mockOutboxRepo{}, &mockProductClient{}, zerolog.Nop())

	order, err := uc.GetOrderByID(context.Background(), 1, 42)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if order.ID != 1 {
		t.Fatalf("expected order ID 1, got %d", order.ID)
	}
}

func TestGetOrderByID_IDOR_Prevention(t *testing.T) {
	orderRepo := newMockOrderRepo()
	orderRepo.orders[1] = &entity.Order{
		ID: 1, UserID: 42, TotalPrice: 100.00, Status: entity.OrderStatusPending,
	}

	uc := orderUC.New(nil, orderRepo, &mockOutboxRepo{}, &mockProductClient{}, zerolog.Nop())

	_, err := uc.GetOrderByID(context.Background(), 1, 99) // wrong user
	if !errors.Is(err, errutil.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for IDOR, got: %v", err)
	}
}

func TestUpdateOrderStatus_Success(t *testing.T) {
	orderRepo := newMockOrderRepo()
	orderRepo.orders[1] = &entity.Order{
		ID: 1, UserID: 42, TotalPrice: 100.00, Status: entity.OrderStatusPending,
	}

	uc := orderUC.New(nil, orderRepo, &mockOutboxRepo{}, &mockProductClient{}, zerolog.Nop())

	err := uc.UpdateOrderStatus(context.Background(), 1, entity.OrderStatusPaid)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if orderRepo.orders[1].Status != entity.OrderStatusPaid {
		t.Fatalf("expected status 'paid', got %s", orderRepo.orders[1].Status)
	}
}

// Placeholder to satisfy the compiler — pgxpool.Pool is only used in CreateOrder
var _ *pgxpool.Pool
