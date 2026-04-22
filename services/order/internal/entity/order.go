package entity

import "time"

// OrderStatus represents the lifecycle state of an order.
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusFailed    OrderStatus = "failed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// Order represents the core order domain model.
type Order struct {
	ID         int64       `json:"id"`
	UserID     int64       `json:"user_id"`
	TotalPrice float64     `json:"total_price"`
	Status     OrderStatus `json:"status"`
	Items      []OrderItem `json:"items"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// OrderItem represents a single line item in an order.
type OrderItem struct {
	ID        int64   `json:"id"`
	OrderID   int64   `json:"order_id"`
	ProductID int64   `json:"product_id"`
	Quantity  int32   `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

// CreateOrderInput holds the validated input for creating an order.
type CreateOrderInput struct {
	UserID int64
	Items  []OrderItemInput
}

// OrderItemInput is one line item in a new order request.
type OrderItemInput struct {
	ProductID int64
	Quantity  int32
}

// OrderListResult is a paginated list of orders.
type OrderListResult struct {
	Orders     []Order
	TotalCount int64
	Page       int32
	TotalPages int32
}
