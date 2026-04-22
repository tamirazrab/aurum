package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// problemDetail matches RFC 7807 responses from the gateway.
type problemDetail struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// GatewayClient performs JSON requests against the API gateway.
type GatewayClient struct {
	BaseURL string
	HTTP    *http.Client
}

func (c *GatewayClient) url(path string) string {
	base := strings.TrimRight(c.BaseURL, "/")
	return base + path
}

func (c *GatewayClient) doJSON(ctx context.Context, method, path string, body any, authToken string, out any) (int, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, fmt.Errorf("marshal body: %w", err)
		}
		rdr = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.url(path), rdr)
	if err != nil {
		return 0, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, fmt.Errorf("read body: %w", err)
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return resp.StatusCode, fmt.Errorf("unmarshal (%d): %w body=%q", resp.StatusCode, err, truncate(string(raw), 200))
		}
	}
	return resp.StatusCode, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

type registerRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerResponse struct {
	UserID int64 `json:"user_id"`
}

func (c *GatewayClient) Register(ctx context.Context, fullName, email, password string) (int64, int, error) {
	var out registerResponse
	code, err := c.doJSON(ctx, http.MethodPost, "/api/v1/auth/register", registerRequest{
		FullName: fullName, Email: email, Password: password,
	}, "", &out)
	return out.UserID, code, err
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken          string       `json:"access_token"`
	AccessTokenExpiresAt string       `json:"access_token_expires_at"`
	RefreshToken         string       `json:"refresh_token"`
	User                 userResponse `json:"user"`
}

type userResponse struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

func (c *GatewayClient) Login(ctx context.Context, email, password string) (*loginResponse, int, error) {
	var out loginResponse
	code, err := c.doJSON(ctx, http.MethodPost, "/api/v1/auth/login", loginRequest{
		Email: email, Password: password,
	}, "", &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

type refreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (c *GatewayClient) RefreshToken(ctx context.Context, refreshToken string) (*loginResponse, int, error) {
	var out loginResponse
	code, err := c.doJSON(ctx, http.MethodPost, "/api/v1/auth/refresh", refreshTokenRequest{
		RefreshToken: refreshToken,
	}, "", &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

func (c *GatewayClient) GetCurrentUser(ctx context.Context, accessToken string) (*userResponse, int, error) {
	var out userResponse
	code, err := c.doJSON(ctx, http.MethodGet, "/api/v1/users/me", nil, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

type createProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int32   `json:"stock"`
}

type productResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int32   `json:"stock"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type listProductsResponse struct {
	Products   []productResponse `json:"products"`
	TotalCount int64             `json:"total_count"`
	Page       int32             `json:"page"`
	TotalPages int32             `json:"total_pages"`
}

func (c *GatewayClient) CreateProduct(ctx context.Context, accessToken, name, description string, price float64, stock int32) (*productResponse, int, error) {
	var out productResponse
	code, err := c.doJSON(ctx, http.MethodPost, "/api/v1/products", createProductRequest{
		Name: name, Description: description, Price: price, Stock: stock,
	}, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

func (c *GatewayClient) GetProduct(ctx context.Context, accessToken string, productID int64) (*productResponse, int, error) {
	var out productResponse
	path := fmt.Sprintf("/api/v1/products/%d", productID)
	code, err := c.doJSON(ctx, http.MethodGet, path, nil, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

func (c *GatewayClient) ListProducts(ctx context.Context, accessToken string, page, pageSize int) (*listProductsResponse, int, error) {
	var out listProductsResponse
	q := "/api/v1/products?page=" + strconv.Itoa(page) + "&page_size=" + strconv.Itoa(pageSize)
	code, err := c.doJSON(ctx, http.MethodGet, q, nil, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

func (c *GatewayClient) UpdateProduct(ctx context.Context, accessToken string, productID int64, name, description string, price float64, stock int32) (*productResponse, int, error) {
	var out productResponse
	path := fmt.Sprintf("/api/v1/products/%d", productID)
	code, err := c.doJSON(ctx, http.MethodPut, path, createProductRequest{
		Name: name, Description: description, Price: price, Stock: stock,
	}, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

func (c *GatewayClient) DeleteProduct(ctx context.Context, accessToken string, productID int64) (int, error) {
	path := fmt.Sprintf("/api/v1/products/%d", productID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, accessToken, nil)
}

type orderItemRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int32 `json:"quantity"`
}

type createOrderRequest struct {
	Items []orderItemRequest `json:"items"`
}

type orderItemResponse struct {
	ID        int64   `json:"id"`
	ProductID int64   `json:"product_id"`
	Quantity  int32   `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

type orderResponse struct {
	ID         int64               `json:"id"`
	UserID     int64               `json:"user_id"`
	TotalPrice float64             `json:"total_price"`
	Status     string              `json:"status"`
	Items      []orderItemResponse `json:"items"`
}

func (c *GatewayClient) CreateOrder(ctx context.Context, accessToken string, items []orderItemRequest) (*orderResponse, int, error) {
	var out orderResponse
	code, err := c.doJSON(ctx, http.MethodPost, "/api/v1/orders", createOrderRequest{Items: items}, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

func (c *GatewayClient) GetOrder(ctx context.Context, accessToken string, orderID int64) (*orderResponse, int, error) {
	var out orderResponse
	path := fmt.Sprintf("/api/v1/orders/%d", orderID)
	code, err := c.doJSON(ctx, http.MethodGet, path, nil, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

type listOrdersResponse struct {
	Orders     []orderResponse `json:"orders"`
	TotalCount int64           `json:"total_count"`
	Page       int32           `json:"page"`
	TotalPages int32           `json:"total_pages"`
}

func (c *GatewayClient) ListOrders(ctx context.Context, accessToken string, page, pageSize int) (*listOrdersResponse, int, error) {
	var out listOrdersResponse
	q := "/api/v1/orders?page=" + strconv.Itoa(page) + "&page_size=" + strconv.Itoa(pageSize)
	code, err := c.doJSON(ctx, http.MethodGet, q, nil, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

type paymentResponse struct {
	ID       int64   `json:"id"`
	OrderID  int64   `json:"order_id"`
	UserID   int64   `json:"user_id"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Status   string  `json:"status"`
}

func (c *GatewayClient) GetPaymentByOrder(ctx context.Context, accessToken string, orderID int64) (*paymentResponse, int, error) {
	var out paymentResponse
	path := fmt.Sprintf("/api/v1/payments/order/%d", orderID)
	code, err := c.doJSON(ctx, http.MethodGet, path, nil, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

type initiateCheckoutRequest struct {
	OrderID       int64  `json:"order_id"`
	CustomerEmail string `json:"customer_email"`
	SuccessURL    string `json:"success_url"`
	CancelURL     string `json:"cancel_url"`
}

type initiateCheckoutResponse struct {
	PaymentID   int64  `json:"payment_id"`
	CheckoutURL string `json:"checkout_url"`
	SessionID   string `json:"session_id"`
	Status      string `json:"status"`
}

func (c *GatewayClient) InitiateCheckout(ctx context.Context, accessToken string, orderID int64, customerEmail, successURL, cancelURL string) (*initiateCheckoutResponse, int, error) {
	var out initiateCheckoutResponse
	code, err := c.doJSON(ctx, http.MethodPost, "/api/v1/payments/checkout", initiateCheckoutRequest{
		OrderID: orderID, CustomerEmail: customerEmail, SuccessURL: successURL, CancelURL: cancelURL,
	}, accessToken, &out)
	if err != nil {
		return nil, code, err
	}
	return &out, code, nil
}

// DoRaw issues a request without JSON unmarshalling; useful for error assertions.
func (c *GatewayClient) DoRaw(ctx context.Context, method, path string, body []byte, headers map[string]string) (*http.Response, error) {
	var rdr io.Reader
	if len(body) > 0 {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url(path), rdr)
	if err != nil {
		return nil, err
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.HTTP.Do(req)
}
