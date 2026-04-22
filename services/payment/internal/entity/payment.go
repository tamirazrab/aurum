package entity

import "time"

// PaymentStatus represents the lifecycle state of a payment.
type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusPaid       PaymentStatus = "paid"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusRefunded   PaymentStatus = "refunded"
)

// Payment represents the core payment domain model.
type Payment struct {
	ID                  int64         `json:"id"`
	OrderID             int64         `json:"order_id"`
	UserID              int64         `json:"user_id"`
	Amount              float64       `json:"amount"`
	Currency            string        `json:"currency"`
	Status              PaymentStatus `json:"status"`
	StripeSessionID     string        `json:"stripe_session_id,omitempty"`
	StripePaymentIntent string        `json:"stripe_payment_intent,omitempty"`
	CreatedAt           time.Time     `json:"created_at"`
	PaidAt              *time.Time    `json:"paid_at,omitempty"`
}

// CreatePaymentInput holds the input for creating a payment record.
type CreatePaymentInput struct {
	OrderID  int64
	UserID   int64
	Amount   float64
	Currency string
}

// CheckoutSession contains the Stripe checkout session details.
type CheckoutSession struct {
	PaymentID   int64
	CheckoutURL string
	SessionID   string
	Status      PaymentStatus
	ExpiresAt   time.Time
}
