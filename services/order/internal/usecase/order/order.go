package order

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/services/order/internal/entity"
	"github.com/ducnpdev/godev-kit/services/order/internal/repo"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"
)

// UseCase implements order business logic with transactional outbox for
// reliable event publishing. CreateOrder writes order rows and an outbox
// event in a single database transaction — no event is lost even if
// Kafka is temporarily unavailable.
type UseCase struct {
	txManager            repo.TxManager
	orderRepo            repo.OrderRepo
	outboxRepo           repo.OutboxRepo
	productServiceClient repo.ProductServiceClient
	logger               zerolog.Logger
}

// New creates a new order UseCase.
func New(
	txManager repo.TxManager,
	orderRepo repo.OrderRepo,
	outboxRepo repo.OutboxRepo,
	productServiceClient repo.ProductServiceClient,
	logger zerolog.Logger,
) *UseCase {
	return &UseCase{
		txManager:            txManager,
		orderRepo:            orderRepo,
		outboxRepo:           outboxRepo,
		productServiceClient: productServiceClient,
		logger:               logger,
	}
}

// CreateOrder creates a new order with the transactional outbox pattern:
//  1. Begin transaction
//  2. Validate stock via gRPC to product service
//  3. Insert order + order items
//  4. Insert outbox event (order.created)
//  5. Commit transaction
//
// The outbox relay (a separate goroutine) polls the outbox table and
// publishes events to Kafka. This guarantees eventual consistency
// between the database and the message broker.
func (uc *UseCase) CreateOrder(ctx context.Context, input entity.CreateOrderInput) (*entity.Order, error) {
	var totalPrice float64
	orderItems := make([]entity.OrderItem, 0, len(input.Items))

	for _, item := range input.Items {
		product, err := uc.productServiceClient.GetProduct(ctx, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("UseCase - CreateOrder - GetProduct(%d): %w", item.ProductID, err)
		}

		if product.Stock < item.Quantity {
			return nil, errutil.Wrap(errutil.ErrInsufficientStock,
				"product %d: requested %d, available %d", item.ProductID, item.Quantity, product.Stock)
		}

		unitPrice := product.Price
		totalPrice += unitPrice * float64(item.Quantity)

		orderItems = append(orderItems, entity.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: unitPrice,
		})
	}

	var result *entity.Order

	err := uc.txManager.RunInTx(ctx, func(tx pgx.Tx) error {
		order, err := uc.orderRepo.CreateWithTx(ctx, tx, entity.Order{
			UserID:     input.UserID,
			TotalPrice: totalPrice,
			Status:     entity.OrderStatusPending,
		}, orderItems)
		if err != nil {
			return fmt.Errorf("orderRepo.CreateWithTx: %w", err)
		}

		eventPayload, err := json.Marshal(order)
		if err != nil {
			return fmt.Errorf("json.Marshal(order): %w", err)
		}

		if err := uc.outboxRepo.InsertWithTx(ctx, tx, entity.OutboxEvent{
			AggregateType: "order",
			AggregateID:   strconv.FormatInt(order.ID, 10),
			EventType:     entity.EventTypeOrderCreated,
			Payload:       eventPayload,
		}); err != nil {
			return fmt.Errorf("outboxRepo.InsertWithTx: %w", err)
		}

		result = order
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("UseCase - CreateOrder: %w", err)
	}

	uc.logger.Info().
		Int64("order_id", result.ID).
		Int64("user_id", result.UserID).
		Float64("total_price", result.TotalPrice).
		Msg("order created with outbox event")

	return result, nil
}

// GetOrderByID retrieves an order, enforcing IDOR prevention by checking user_id.
func (uc *UseCase) GetOrderByID(ctx context.Context, orderID, userID int64) (*entity.Order, error) {
	order, err := uc.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("UseCase - GetOrderByID - orderRepo.GetByID: %w", err)
	}

	if order.UserID != userID {
		return nil, errutil.Wrap(errutil.ErrForbidden, "order %d does not belong to user %d", orderID, userID)
	}

	return order, nil
}

// ListOrdersByUser returns a paginated list of orders for the given user.
func (uc *UseCase) ListOrdersByUser(ctx context.Context, userID int64, page, pageSize int32) (*entity.OrderListResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 15
	}

	offset := (page - 1) * pageSize
	orders, totalCount, err := uc.orderRepo.ListByUserID(ctx, userID, int(offset), int(pageSize))
	if err != nil {
		return nil, fmt.Errorf("UseCase - ListOrdersByUser - orderRepo.ListByUserID: %w", err)
	}

	totalPages := int32(math.Ceil(float64(totalCount) / float64(pageSize)))

	return &entity.OrderListResult{
		Orders: orders, TotalCount: totalCount, Page: page, TotalPages: totalPages,
	}, nil
}

// UpdateOrderStatus changes the status of an order (e.g., after payment).
func (uc *UseCase) UpdateOrderStatus(ctx context.Context, orderID int64, status entity.OrderStatus) error {
	if err := uc.orderRepo.UpdateStatus(ctx, orderID, status); err != nil {
		return fmt.Errorf("UseCase - UpdateOrderStatus - orderRepo.UpdateStatus: %w", err)
	}

	uc.logger.Info().Int64("order_id", orderID).Str("status", string(status)).Msg("order status updated")
	return nil
}
