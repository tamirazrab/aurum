package repo

import (
	"context"

	"github.com/ducnpdev/godev-kit/services/payment/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=./mocks/mock_repo.go -package=mocks

// PaymentRepo defines data access for payment persistence.
// The UNIQUE constraint on order_id ensures idempotent payment creation.
type PaymentRepo interface {
	Create(ctx context.Context, payment entity.Payment) (*entity.Payment, error)
	GetByOrderID(ctx context.Context, orderID int64) (*entity.Payment, error)
	GetByStripeSessionID(ctx context.Context, sessionID string) (*entity.Payment, error)
	UpdateStatus(ctx context.Context, paymentID int64, status entity.PaymentStatus, stripePaymentIntent string) error
	UpdateStripeSession(ctx context.Context, paymentID int64, sessionID, checkoutURL string) error
	MarkAsPaid(ctx context.Context, paymentID int64, stripePaymentIntent string) error
}

// PaymentGateway abstracts the Stripe API so it can be mocked in tests.
type PaymentGateway interface {
	CreateCheckoutSession(ctx context.Context, params CheckoutParams) (*CheckoutResult, error)
	VerifyWebhookSignature(rawBody []byte, signature string) (*WebhookEvent, error)
}

// CheckoutParams holds the parameters for creating a Stripe Checkout Session.
type CheckoutParams struct {
	PaymentID     int64
	OrderID       int64
	Amount        float64
	Currency      string
	CustomerEmail string
	SuccessURL    string
	CancelURL     string
}

// CheckoutResult contains the Stripe checkout session details.
type CheckoutResult struct {
	SessionID   string
	CheckoutURL string
	ExpiresAt   int64
}

// WebhookEvent represents a parsed Stripe webhook event.
type WebhookEvent struct {
	Type            string
	SessionID       string
	PaymentIntentID string
}

// OrderServiceClient abstracts the gRPC call to the order service.
type OrderServiceClient interface {
	UpdateOrderStatus(ctx context.Context, orderID int64, status string) error
}
