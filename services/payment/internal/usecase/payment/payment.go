package payment

import (
	"context"
	"fmt"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/services/payment/internal/entity"
	"github.com/ducnpdev/godev-kit/services/payment/internal/repo"
	"github.com/rs/zerolog"
)

// UseCase implements payment business logic with Stripe integration.
type UseCase struct {
	paymentRepo  repo.PaymentRepo
	gateway      repo.PaymentGateway
	orderClient  repo.OrderServiceClient
	logger       zerolog.Logger
}

func New(
	paymentRepo repo.PaymentRepo,
	gateway repo.PaymentGateway,
	orderClient repo.OrderServiceClient,
	logger zerolog.Logger,
) *UseCase {
	return &UseCase{
		paymentRepo: paymentRepo,
		gateway:     gateway,
		orderClient: orderClient,
		logger:      logger,
	}
}

// CreatePayment creates a payment record. The UNIQUE(order_id) constraint
// in the database ensures idempotent inserts — calling this twice with the
// same order_id returns an ErrAlreadyExists.
func (uc *UseCase) CreatePayment(ctx context.Context, input entity.CreatePaymentInput) (*entity.Payment, error) {
	existing, _ := uc.paymentRepo.GetByOrderID(ctx, input.OrderID)
	if existing != nil {
		uc.logger.Info().Int64("order_id", input.OrderID).Msg("payment already exists, returning existing")
		return existing, nil
	}

	payment, err := uc.paymentRepo.Create(ctx, entity.Payment{
		OrderID:  input.OrderID,
		UserID:   input.UserID,
		Amount:   input.Amount,
		Currency: input.Currency,
		Status:   entity.PaymentStatusPending,
	})
	if err != nil {
		return nil, fmt.Errorf("UseCase - CreatePayment - paymentRepo.Create: %w", err)
	}

	uc.logger.Info().Int64("payment_id", payment.ID).Int64("order_id", payment.OrderID).Msg("payment created")
	return payment, nil
}

// GetByOrderID retrieves a payment by order ID with IDOR prevention.
func (uc *UseCase) GetByOrderID(ctx context.Context, orderID, userID int64) (*entity.Payment, error) {
	payment, err := uc.paymentRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("UseCase - GetByOrderID: %w", err)
	}

	if payment.UserID != userID {
		return nil, errutil.Wrap(errutil.ErrForbidden, "payment for order %d does not belong to user %d", orderID, userID)
	}

	return payment, nil
}

// InitiateCheckout creates a Stripe Checkout Session for the given order.
func (uc *UseCase) InitiateCheckout(ctx context.Context, orderID, userID int64, email, successURL, cancelURL string) (*entity.CheckoutSession, error) {
	payment, err := uc.paymentRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("UseCase - InitiateCheckout - GetByOrderID: %w", err)
	}

	if payment.UserID != userID {
		return nil, errutil.Wrap(errutil.ErrForbidden, "payment for order %d does not belong to user %d", orderID, userID)
	}

	if payment.Status != entity.PaymentStatusPending {
		return nil, errutil.Wrap(errutil.ErrInvalidInput, "payment is already in status %s", payment.Status)
	}

	result, err := uc.gateway.CreateCheckoutSession(ctx, repo.CheckoutParams{
		PaymentID:     payment.ID,
		OrderID:       payment.OrderID,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		CustomerEmail: email,
		SuccessURL:    successURL,
		CancelURL:     cancelURL,
	})
	if err != nil {
		return nil, fmt.Errorf("UseCase - InitiateCheckout - gateway.CreateCheckoutSession: %w", err)
	}

	if err := uc.paymentRepo.UpdateStripeSession(ctx, payment.ID, result.SessionID, result.CheckoutURL); err != nil {
		return nil, fmt.Errorf("UseCase - InitiateCheckout - UpdateStripeSession: %w", err)
	}

	uc.logger.Info().
		Int64("payment_id", payment.ID).
		Str("session_id", result.SessionID).
		Msg("stripe checkout session created")

	return &entity.CheckoutSession{
		PaymentID:   payment.ID,
		CheckoutURL: result.CheckoutURL,
		SessionID:   result.SessionID,
		Status:      entity.PaymentStatusProcessing,
	}, nil
}

// HandleStripeWebhook processes a verified Stripe webhook event and updates
// the payment and order status accordingly.
func (uc *UseCase) HandleStripeWebhook(ctx context.Context, rawBody []byte, signature string) error {
	event, err := uc.gateway.VerifyWebhookSignature(rawBody, signature)
	if err != nil {
		return errutil.Wrap(errutil.ErrUnauthorized, "invalid webhook signature")
	}

	switch event.Type {
	case "checkout.session.completed":
		payment, err := uc.paymentRepo.GetByStripeSessionID(ctx, event.SessionID)
		if err != nil {
			return fmt.Errorf("UseCase - HandleStripeWebhook - GetByStripeSessionID: %w", err)
		}

		if err := uc.paymentRepo.MarkAsPaid(ctx, payment.ID, event.PaymentIntentID); err != nil {
			return fmt.Errorf("UseCase - HandleStripeWebhook - MarkAsPaid: %w", err)
		}

		if err := uc.orderClient.UpdateOrderStatus(ctx, payment.OrderID, "paid"); err != nil {
			uc.logger.Error().Err(err).Int64("order_id", payment.OrderID).Msg("failed to update order status after payment")
		}

		uc.logger.Info().Int64("payment_id", payment.ID).Msg("payment completed via webhook")

	case "checkout.session.expired":
		payment, err := uc.paymentRepo.GetByStripeSessionID(ctx, event.SessionID)
		if err != nil {
			return fmt.Errorf("UseCase - HandleStripeWebhook - GetByStripeSessionID: %w", err)
		}

		if err := uc.paymentRepo.UpdateStatus(ctx, payment.ID, entity.PaymentStatusFailed, ""); err != nil {
			return fmt.Errorf("UseCase - HandleStripeWebhook - UpdateStatus(failed): %w", err)
		}

		if err := uc.orderClient.UpdateOrderStatus(ctx, payment.OrderID, "failed"); err != nil {
			uc.logger.Error().Err(err).Int64("order_id", payment.OrderID).Msg("failed to update order status after expiry")
		}

		uc.logger.Info().Int64("payment_id", payment.ID).Msg("payment expired via webhook")

	default:
		uc.logger.Debug().Str("event_type", event.Type).Msg("unhandled webhook event type")
	}

	return nil
}
