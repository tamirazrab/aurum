package stripe

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ducnpdev/godev-kit/services/payment/internal/repo"
	stripelib "github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/stripe/stripe-go/v81/webhook"
)

// Gateway implements repo.PaymentGateway using the Stripe API.
// It handles Checkout Session creation and webhook signature verification.
type Gateway struct {
	webhookSecret string
}

// NewGateway creates a new Stripe gateway. The secretKey is set globally
// on the stripe library as is conventional.
func NewGateway(secretKey, webhookSecret string) *Gateway {
	stripelib.Key = secretKey
	return &Gateway{webhookSecret: webhookSecret}
}

// CreateCheckoutSession creates a Stripe Checkout Session with line items
// derived from the payment amount.
func (g *Gateway) CreateCheckoutSession(_ context.Context, params repo.CheckoutParams) (*repo.CheckoutResult, error) {
	amountInCents := int64(params.Amount * 100)

	checkoutParams := &stripelib.CheckoutSessionParams{
		Mode: stripelib.String(string(stripelib.CheckoutSessionModePayment)),
		LineItems: []*stripelib.CheckoutSessionLineItemParams{
			{
				PriceData: &stripelib.CheckoutSessionLineItemPriceDataParams{
					Currency: stripelib.String(params.Currency),
					ProductData: &stripelib.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripelib.String(fmt.Sprintf("Order #%d", params.OrderID)),
					},
					UnitAmount: stripelib.Int64(amountInCents),
				},
				Quantity: stripelib.Int64(1),
			},
		},
		CustomerEmail: stripelib.String(params.CustomerEmail),
		SuccessURL:    stripelib.String(params.SuccessURL),
		CancelURL:     stripelib.String(params.CancelURL),
		Metadata: map[string]string{
			"payment_id": fmt.Sprintf("%d", params.PaymentID),
			"order_id":   fmt.Sprintf("%d", params.OrderID),
		},
	}

	sess, err := session.New(checkoutParams)
	if err != nil {
		return nil, fmt.Errorf("StripeGateway - CreateCheckoutSession: %w", err)
	}

	return &repo.CheckoutResult{
		SessionID:   sess.ID,
		CheckoutURL: sess.URL,
		ExpiresAt:   sess.ExpiresAt,
	}, nil
}

// VerifyWebhookSignature verifies the Stripe webhook signature and returns
// the parsed event. This uses stripe.ConstructEvent() which is Stripe's
// recommended approach for webhook verification.
func (g *Gateway) VerifyWebhookSignature(rawBody []byte, signature string) (*repo.WebhookEvent, error) {
	event, err := webhook.ConstructEvent(rawBody, signature, g.webhookSecret)
	if err != nil {
		return nil, fmt.Errorf("StripeGateway - VerifyWebhookSignature: %w", err)
	}

	var sessionData struct {
		ID            string `json:"id"`
		PaymentIntent string `json:"payment_intent"`
	}

	if err := json.Unmarshal(event.Data.Raw, &sessionData); err != nil {
		return nil, fmt.Errorf("StripeGateway - VerifyWebhookSignature - unmarshal session: %w", err)
	}

	return &repo.WebhookEvent{
		Type:            string(event.Type),
		SessionID:       sessionData.ID,
		PaymentIntentID: sessionData.PaymentIntent,
	}, nil
}
