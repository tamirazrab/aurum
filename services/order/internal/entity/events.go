package entity

import "time"

// Domain event types published via the transactional outbox.
const (
	EventTypeOrderPaid      = "order.paid"
	EventTypeOrderCancelled = "order.cancelled"
	EventTypeOrderFailed    = "order.failed"
)

// OrderCreatedEvent is the payload published to Kafka when a new order
// is committed. The payment service consumes this to create a payment record.
type OrderCreatedEvent struct {
	OrderID    int64       `json:"order_id"`
	UserID     int64       `json:"user_id"`
	TotalPrice float64     `json:"total_price"`
	Currency   string      `json:"currency"`
	Status     OrderStatus `json:"status"`
	Items      []OrderItem `json:"items"`
	CreatedAt  time.Time   `json:"created_at"`
}
