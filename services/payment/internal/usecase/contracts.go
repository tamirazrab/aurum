package usecase

import (
	"context"

	"github.com/ducnpdev/godev-kit/services/payment/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=./mocks/mock_usecase.go -package=mocks

// PaymentUseCase defines business logic for payment processing.
type PaymentUseCase interface {
	CreatePayment(ctx context.Context, input entity.CreatePaymentInput) (*entity.Payment, error)
	GetByOrderID(ctx context.Context, orderID, userID int64) (*entity.Payment, error)
	InitiateCheckout(ctx context.Context, orderID, userID int64, email, successURL, cancelURL string) (*entity.CheckoutSession, error)
	HandleStripeWebhook(ctx context.Context, rawBody []byte, signature string) error
}
