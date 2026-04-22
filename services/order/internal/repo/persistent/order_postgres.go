package persistent

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/pkg/postgres"
	"github.com/ducnpdev/godev-kit/services/order/internal/entity"
	"github.com/jackc/pgx/v5"
)

// OrderPostgresRepo implements repo.OrderRepo using PostgreSQL.
type OrderPostgresRepo struct {
	*postgres.Postgres
}

func NewOrderPostgresRepo(pg *postgres.Postgres) *OrderPostgresRepo {
	return &OrderPostgresRepo{pg}
}

// CreateWithTx inserts an order and its items within an existing transaction.
// This is used by the transactional outbox pattern to ensure atomicity.
func (r *OrderPostgresRepo) CreateWithTx(ctx context.Context, tx pgx.Tx, order entity.Order, items []entity.OrderItem) (*entity.Order, error) {
	orderSQL := `INSERT INTO orders (user_id, total_price, status) VALUES ($1, $2, $3) RETURNING id, user_id, total_price, status, created_at, updated_at`

	var result entity.Order
	err := tx.QueryRow(ctx, orderSQL, order.UserID, order.TotalPrice, order.Status).Scan(
		&result.ID, &result.UserID, &result.TotalPrice, &result.Status, &result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("OrderPostgresRepo - CreateWithTx - order insert: %w", err)
	}

	for _, item := range items {
		itemSQL := `INSERT INTO order_items (order_id, product_id, quantity, unit_price) VALUES ($1, $2, $3, $4) RETURNING id`
		var itemID int64
		err := tx.QueryRow(ctx, itemSQL, result.ID, item.ProductID, item.Quantity, item.UnitPrice).Scan(&itemID)
		if err != nil {
			return nil, fmt.Errorf("OrderPostgresRepo - CreateWithTx - item insert: %w", err)
		}

		result.Items = append(result.Items, entity.OrderItem{
			ID: itemID, OrderID: result.ID,
			ProductID: item.ProductID, Quantity: item.Quantity, UnitPrice: item.UnitPrice,
		})
	}

	return &result, nil
}

func (r *OrderPostgresRepo) GetByID(ctx context.Context, orderID int64) (*entity.Order, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "total_price", "status", "created_at", "updated_at").
		From("orders").
		Where(squirrel.Eq{"id": orderID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("OrderPostgresRepo - GetByID - Builder: %w", err)
	}

	var order entity.Order
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&order.ID, &order.UserID, &order.TotalPrice, &order.Status, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errutil.Wrap(errutil.ErrNotFound, "order %d", orderID)
		}
		return nil, fmt.Errorf("OrderPostgresRepo - GetByID - QueryRow: %w", err)
	}

	itemsSQL := `SELECT id, order_id, product_id, quantity, unit_price FROM order_items WHERE order_id = $1`
	rows, err := r.Pool.Query(ctx, itemsSQL, orderID)
	if err != nil {
		return nil, fmt.Errorf("OrderPostgresRepo - GetByID - items Query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item entity.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.UnitPrice); err != nil {
			return nil, fmt.Errorf("OrderPostgresRepo - GetByID - items Scan: %w", err)
		}
		order.Items = append(order.Items, item)
	}

	return &order, nil
}

func (r *OrderPostgresRepo) ListByUserID(ctx context.Context, userID int64, offset, limit int) ([]entity.Order, int64, error) {
	countSQL := `SELECT COUNT(*) FROM orders WHERE user_id = $1`
	var totalCount int64
	if err := r.Pool.QueryRow(ctx, countSQL, userID).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("OrderPostgresRepo - ListByUserID - count: %w", err)
	}

	sql, args, err := r.Builder.
		Select("id", "user_id", "total_price", "status", "created_at", "updated_at").
		From("orders").
		Where(squirrel.Eq{"user_id": userID}).
		OrderBy("created_at DESC").
		Limit(uint64(limit)).Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("OrderPostgresRepo - ListByUserID - Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("OrderPostgresRepo - ListByUserID - Query: %w", err)
	}
	defer rows.Close()

	var orders []entity.Order
	for rows.Next() {
		var o entity.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.TotalPrice, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("OrderPostgresRepo - ListByUserID - Scan: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, totalCount, nil
}

func (r *OrderPostgresRepo) UpdateStatus(ctx context.Context, orderID int64, status entity.OrderStatus) error {
	sql, args, err := r.Builder.
		Update("orders").
		Set("status", status).
		Set("updated_at", squirrel.Expr("NOW()")).
		Where(squirrel.Eq{"id": orderID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("OrderPostgresRepo - UpdateStatus - Builder: %w", err)
	}

	result, err := r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("OrderPostgresRepo - UpdateStatus - Exec: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errutil.Wrap(errutil.ErrNotFound, "order %d", orderID)
	}
	return nil
}
