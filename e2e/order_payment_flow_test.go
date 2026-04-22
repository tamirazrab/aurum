//go:build e2e

package e2e

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOrderFlow_CreateOrder_EventuallyHasPaymentRecord(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	uid, code, err := gw.Register(ctx, "E2E Order", email, "password-ok-8chars")
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, code)

	login, code, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, code)
	token := login.AccessToken

	prod, code, err := gw.CreateProduct(ctx, token, "E2E Widget", "for e2e", 12.99, 100)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, code)

	t.Run("order_total_matches_payment_amount_after_async_create", func(t *testing.T) {
		// GIVEN one line item referencing the created product
		// WHEN the user places an order
		order, code, err := gw.CreateOrder(ctx, token, []orderItemRequest{
			{ProductID: prod.ID, Quantity: 2},
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, code)
		require.Equal(t, "pending", order.Status)
		require.InDelta(t, 2*12.99, order.TotalPrice, 0.01)

		// THEN eventually a payment row exists (Kafka + payment consumer) with matching amount
		pay := waitForPaymentPending(t, gw, token, order.ID)
		require.Equal(t, order.ID, pay.OrderID)
		require.Equal(t, uid, pay.UserID)
		require.InDelta(t, order.TotalPrice, pay.Amount, 0.01)
		require.Equal(t, "pending", pay.Status)
	})
}

func TestOrderFlow_GetOrder_ReturnsNotFoundForUnknownID(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "E2E NF", email, "password-ok-8chars")
	require.NoError(t, err)
	login, _, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)

	t.Run("nonexistent_order_id", func(t *testing.T) {
		// GIVEN an authenticated user and an order id that does not exist
		// WHEN they fetch that order
		_, code, err := gw.GetOrder(ctx, login.AccessToken, 999999999)
		require.NoError(t, err)

		// THEN the API returns 404
		require.Equal(t, http.StatusNotFound, code)
	})
}

// Full "payment failed → order failed" is driven by signed Stripe webhooks (e.g. checkout.session.expired)
// in payment-service; this suite does not forge webhook signatures. Use Stripe CLI or set webhook helpers later.
func TestPaymentFlow_Checkout_InitiateSession(t *testing.T) {
	if testEnv.StripeSecretKey == "" {
		t.Skip("set E2E_STRIPE_SECRET_KEY and ensure payment-service uses a valid Stripe test key")
	}

	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "E2E Stripe", email, "password-ok-8chars")
	require.NoError(t, err)
	login, _, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)
	token := login.AccessToken

	prod, _, err := gw.CreateProduct(ctx, token, "Stripe Widget", "e2e", 5.00, 10)
	require.NoError(t, err)
	order, _, err := gw.CreateOrder(ctx, token, []orderItemRequest{{ProductID: prod.ID, Quantity: 1}})
	require.NoError(t, err)
	waitForPaymentPending(t, gw, token, order.ID)

	t.Run("checkout_returns_session_url_when_stripe_configured", func(t *testing.T) {
		// GIVEN payment row in pending state and a live Stripe configuration on payment-service
		// WHEN checkout is initiated
		out, code, err := gw.InitiateCheckout(ctx, token, order.ID, email,
			"https://example.com/success", "https://example.com/cancel")
		require.NoError(t, err)

		// THEN the gateway returns a checkout URL (real Stripe test mode)
		require.Equal(t, http.StatusOK, code)
		require.NotEmpty(t, out.CheckoutURL)
		require.NotEmpty(t, out.SessionID)
	})
}
