//go:build e2e

package e2e

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProductFlow_ValidationAndPaths(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "E2E Product Edge", email, "password-ok-8chars")
	require.NoError(t, err)
	login, _, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)
	token := login.AccessToken

	t.Run("zero_price_returns_400", func(t *testing.T) {
		// GIVEN create product with price not greater than zero
		_, code, err := gw.CreateProduct(ctx, token, "Bad Price", "", 0, 10)
		require.NoError(t, err)
		require.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("negative_stock_returns_400", func(t *testing.T) {
		// GIVEN stock below zero
		_, code, err := gw.CreateProduct(ctx, token, "Bad Stock", "", 9.99, -1)
		require.NoError(t, err)
		require.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("short_name_returns_400", func(t *testing.T) {
		// GIVEN name shorter than min length
		_, code, err := gw.CreateProduct(ctx, token, "x", "", 9.99, 1)
		require.NoError(t, err)
		require.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("non_numeric_product_id_returns_400", func(t *testing.T) {
		// GIVEN path id is not an integer
		resp, err := gw.DoRaw(ctx, http.MethodGet, "/api/v1/products/not-a-number", nil, map[string]string{
			"Authorization": "Bearer " + token,
		})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("unknown_product_id_not_ok", func(t *testing.T) {
		// GIVEN a product id that does not exist
		// WHEN fetching it
		resp, err := gw.DoRaw(ctx, http.MethodGet, "/api/v1/products/999999999999", nil, map[string]string{
			"Authorization": "Bearer " + token,
		})
		require.NoError(t, err)
		defer resp.Body.Close()

		// THEN the response must not be success (typically 404)
		require.NotEqual(t, http.StatusOK, resp.StatusCode)
	})
}

func TestOrderFlow_ValidationAndStock(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "E2E Order Edge", email, "password-ok-8chars")
	require.NoError(t, err)
	login, _, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)
	token := login.AccessToken

	t.Run("empty_items_returns_400", func(t *testing.T) {
		// GIVEN order payload with no line items
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/orders", []byte(`{"items":[]}`), map[string]string{
			"Authorization": "Bearer " + token,
		})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("non_numeric_order_id_returns_400", func(t *testing.T) {
		// GIVEN order id segment is not numeric
		resp, err := gw.DoRaw(ctx, http.MethodGet, "/api/v1/orders/abc", nil, map[string]string{
			"Authorization": "Bearer " + token,
		})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("insufficient_stock_returns_412", func(t *testing.T) {
		// GIVEN a product with only one unit in stock
		prod, code, err := gw.CreateProduct(ctx, token, "Low Stock Widget", "", 4.00, 1)
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, code)

		// WHEN ordering more than available
		_, code, err = gw.CreateOrder(ctx, token, []orderItemRequest{{ProductID: prod.ID, Quantity: 2}})
		require.NoError(t, err)

		// THEN the API returns precondition failed
		require.Equal(t, http.StatusPreconditionFailed, code)
	})
}

func TestPaymentFlow_IDORAndValidation(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	emailA := uniqueEmail(t)
	emailB := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "Pay Owner", emailA, "password-ok-8chars")
	require.NoError(t, err)
	loginA, _, err := gw.Login(ctx, emailA, "password-ok-8chars")
	require.NoError(t, err)

	_, _, err = gw.Register(ctx, "Pay Stranger", emailB, "password-ok-8chars")
	require.NoError(t, err)
	loginB, _, err := gw.Login(ctx, emailB, "password-ok-8chars")
	require.NoError(t, err)

	prod, _, err := gw.CreateProduct(ctx, loginA.AccessToken, "Pay Item", "", 2.00, 5)
	require.NoError(t, err)
	order, _, err := gw.CreateOrder(ctx, loginA.AccessToken, []orderItemRequest{{ProductID: prod.ID, Quantity: 1}})
	require.NoError(t, err)
	waitForPaymentPending(t, gw, loginA.AccessToken, order.ID)

	t.Run("stranger_cannot_read_others_payment", func(t *testing.T) {
		// GIVEN a payment row for user A's order
		// WHEN user B requests payment by that order id
		_, code, err := gw.GetPaymentByOrder(ctx, loginB.AccessToken, order.ID)
		require.NoError(t, err)

		// THEN access is denied
		require.Equal(t, http.StatusForbidden, code)
	})

	t.Run("non_numeric_order_id_in_path_returns_400", func(t *testing.T) {
		resp, err := gw.DoRaw(ctx, http.MethodGet, "/api/v1/payments/order/xyz", nil, map[string]string{
			"Authorization": "Bearer " + loginA.AccessToken,
		})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("checkout_invalid_email_returns_400", func(t *testing.T) {
		body := fmt.Sprintf(`{"order_id":%d,"customer_email":"not-an-email","success_url":"https://example.com/ok","cancel_url":"https://example.com/cancel"}`,
			order.ID)
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/payments/checkout", []byte(body), map[string]string{
			"Authorization": "Bearer " + loginA.AccessToken,
		})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("checkout_missing_success_url_returns_400", func(t *testing.T) {
		body := fmt.Sprintf(`{"order_id":%d,"customer_email":%q,"cancel_url":"https://example.com/cancel"}`,
			order.ID, emailA)
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/payments/checkout", []byte(body), map[string]string{
			"Authorization": "Bearer " + loginA.AccessToken,
		})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("checkout_invalid_json_returns_400", func(t *testing.T) {
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/payments/checkout", []byte(`not-json`), map[string]string{
			"Authorization": "Bearer " + loginA.AccessToken,
		})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("stranger_checkout_others_order_returns_403", func(t *testing.T) {
		body := fmt.Sprintf(`{"order_id":%d,"customer_email":%q,"success_url":"https://example.com/ok","cancel_url":"https://example.com/cancel"}`,
			order.ID, emailB)
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/payments/checkout", []byte(body), map[string]string{
			"Authorization": "Bearer " + loginB.AccessToken,
		})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusForbidden, resp.StatusCode)
	})
}

func TestStripeWebhook_MissingSignature(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	t.Run("returns_400_without_stripe_signature_header", func(t *testing.T) {
		// GIVEN a webhook POST with body but no Stripe-Signature header
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/webhooks/stripe", []byte(`{}`), nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		// WHEN the gateway receives it
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestClient_ContextDeadlineBeforeResponse(t *testing.T) {
	gw := newGatewayClient(t)
	email := uniqueEmail(t)

	ctxReg := context.Background()
	_, _, err := gw.Register(ctxReg, "E2E Deadline", email, "password-ok-8chars")
	require.NoError(t, err)
	login, _, err := gw.Login(ctxReg, email, "password-ok-8chars")
	require.NoError(t, err)
	token := login.AccessToken

	t.Run("list_products_aborts_when_context_expires", func(t *testing.T) {
		// GIVEN a context that expires immediately
		ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
		defer cancel()
		time.Sleep(2 * time.Millisecond)

		// WHEN calling a protected read endpoint under that context
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, gw.url("/api/v1/products?page=1&page_size=5"), nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+token)
		_, err = gw.HTTP.Do(req)

		// THEN the client reports cancellation or deadline (no hang on server)
		require.Error(t, err)
		if !errors.Is(err, context.DeadlineExceeded) {
			require.Contains(t, err.Error(), "deadline")
		}
	})
}
