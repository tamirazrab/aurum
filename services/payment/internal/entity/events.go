package entity

import "time"

// Domain event types for the payment bounded context.
const (
	EventTypePaymentCompleted = "payment.completed"
	EventTypePaymentFailed    = "payment.failed"
)

// PaymentCompletedEvent is emitted when a Stripe checkout session
// completes and the payment transitions to "paid".
type PaymentCompletedEvent struct {
	PaymentID int64     `json:"payment_id"`
	OrderID   int64     `json:"order_id"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	PaidAt    time.Time `json:"paid_at"`
}

// PaymentFailedEvent is emitted when a checkout session expires or
// a payment attempt is definitively rejected.
type PaymentFailedEvent struct {
	PaymentID int64  `json:"payment_id"`
	OrderID   int64  `json:"order_id"`
	Reason    string `json:"reason"`
}
