//go:build e2e

package e2e

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInfrastructure_GatewayUnreachable(t *testing.T) {
	t.Run("no_listener_fails_fast_with_short_timeout", func(t *testing.T) {
		// GIVEN a base URL where no HTTP server is listening
		short := &http.Client{Timeout: 2 * time.Second}
		gw := &GatewayClient{BaseURL: testEnv.BadGatewayURL, HTTP: short}
		ctx := context.Background()

		// WHEN the test issues a request
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, gw.url("/health"), nil)
		require.NoError(t, err)
		_, err = gw.HTTP.Do(req)

		// THEN the client reports an error without hanging for the default long timeout
		require.Error(t, err)
	})
}

func TestOrderFlow_OtherUserCannotReadOrder_IDOR(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	emailA := uniqueEmail(t)
	emailB := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "E2E Owner", emailA, "password-ok-8chars")
	require.NoError(t, err)
	loginA, _, err := gw.Login(ctx, emailA, "password-ok-8chars")
	require.NoError(t, err)

	_, _, err = gw.Register(ctx, "E2E Stranger", emailB, "password-ok-8chars")
	require.NoError(t, err)
	loginB, _, err := gw.Login(ctx, emailB, "password-ok-8chars")
	require.NoError(t, err)

	prod, _, err := gw.CreateProduct(ctx, loginA.AccessToken, "IDOR Item", "", 3.50, 5)
	require.NoError(t, err)
	order, _, err := gw.CreateOrder(ctx, loginA.AccessToken, []orderItemRequest{{ProductID: prod.ID, Quantity: 1}})
	require.NoError(t, err)

	t.Run("stranger_gets_forbidden", func(t *testing.T) {
		// GIVEN user B is authenticated and an order exists for user A
		// WHEN B requests A's order by id
		_, code, err := gw.GetOrder(ctx, loginB.AccessToken, order.ID)
		require.NoError(t, err)

		// THEN the gateway maps gRPC PermissionDenied to HTTP 403
		require.Equal(t, http.StatusForbidden, code)
	})
}

func TestAuthFlow_RefreshToken_RejectsInvalid(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()

	t.Run("bogus_refresh_token", func(t *testing.T) {
		// GIVEN a refresh_token value that is not issued by the auth service
		resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/auth/refresh", []byte(`{"refresh_token":"definitely-not-valid"}`), nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		// WHEN posted to the public refresh endpoint
		// THEN the service returns an error status (typically 401)
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusBadRequest {
			return
		}
		// Some stacks return 500 for unexpected token handling — still a failure outcome
		require.NotEqual(t, http.StatusOK, resp.StatusCode)
	})
}
