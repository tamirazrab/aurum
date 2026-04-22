//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProductFlow_GetListUpdateDelete(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "E2E Catalog", email, "password-ok-8chars")
	require.NoError(t, err)
	login, _, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)
	token := login.AccessToken

	created, code, err := gw.CreateProduct(ctx, token, "Catalog Widget", "original desc", 19.99, 20)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, code)
	require.Positive(t, created.ID)

	t.Run("get_product_matches_create", func(t *testing.T) {
		got, code, err := gw.GetProduct(ctx, token, created.ID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, code)
		require.Equal(t, created.ID, got.ID)
		require.Equal(t, "Catalog Widget", got.Name)
		require.Equal(t, "original desc", got.Description)
		require.InDelta(t, 19.99, got.Price, 0.01)
		require.Equal(t, int32(20), got.Stock)
	})

	t.Run("list_products_includes_created", func(t *testing.T) {
		list, code, err := gw.ListProducts(ctx, token, 1, 50)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, code)
		require.NotEmpty(t, list.Products)
		var found bool
		for _, p := range list.Products {
			if p.ID == created.ID {
				found = true
				require.Equal(t, "Catalog Widget", p.Name)
				break
			}
		}
		require.True(t, found, "created product id %d not in list", created.ID)
		require.GreaterOrEqual(t, list.TotalCount, int64(1))
	})

	t.Run("update_product", func(t *testing.T) {
		updated, code, err := gw.UpdateProduct(ctx, token, created.ID, "Catalog Widget v2", "updated", 21.50, 15)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, code)
		require.Equal(t, created.ID, updated.ID)
		require.Equal(t, "Catalog Widget v2", updated.Name)
		require.InDelta(t, 21.50, updated.Price, 0.01)
		require.Equal(t, int32(15), updated.Stock)
	})

	t.Run("put_invalid_body_returns_400", func(t *testing.T) {
		resp, err := gw.DoRaw(ctx, http.MethodPut, fmt.Sprintf("/api/v1/products/%d", created.ID),
			[]byte(`{"name":"x","description":"","price":1,"stock":1}`), map[string]string{
				"Authorization": "Bearer " + token,
			})
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("delete_then_get_404", func(t *testing.T) {
		code, err := gw.DeleteProduct(ctx, token, created.ID)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, code)

		_, code, err = gw.GetProduct(ctx, token, created.ID)
		require.NoError(t, err)
		require.Equal(t, http.StatusNotFound, code)
	})
}

func TestOrderFlow_ListOrders_IncludesCreated(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "E2E ListOrders", email, "password-ok-8chars")
	require.NoError(t, err)
	login, _, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)
	token := login.AccessToken

	prod, _, err := gw.CreateProduct(ctx, token, "Order List Item", "", 8.00, 10)
	require.NoError(t, err)

	o1, _, err := gw.CreateOrder(ctx, token, []orderItemRequest{{ProductID: prod.ID, Quantity: 1}})
	require.NoError(t, err)
	o2, _, err := gw.CreateOrder(ctx, token, []orderItemRequest{{ProductID: prod.ID, Quantity: 2}})
	require.NoError(t, err)

	list, code, err := gw.ListOrders(ctx, token, 1, 20)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, code)

	ids := make(map[int64]struct{})
	for _, o := range list.Orders {
		ids[o.ID] = struct{}{}
	}
	require.Contains(t, ids, o1.ID)
	require.Contains(t, ids, o2.ID)
	require.GreaterOrEqual(t, list.TotalCount, int64(2))
}

func TestOrderFlow_CreateOrder_UnknownProduct_Returns404(t *testing.T) {
	gw := newGatewayClient(t)
	ctx := context.Background()
	email := uniqueEmail(t)

	_, _, err := gw.Register(ctx, "E2E Unknown Prod", email, "password-ok-8chars")
	require.NoError(t, err)
	login, _, err := gw.Login(ctx, email, "password-ok-8chars")
	require.NoError(t, err)
	token := login.AccessToken

	body := `{"items":[{"product_id":999999999999,"quantity":1}]}`
	resp, err := gw.DoRaw(ctx, http.MethodPost, "/api/v1/orders", []byte(body), map[string]string{
		"Authorization": "Bearer " + token,
	})
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}
