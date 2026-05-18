package http

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/auth"
	orderv1 "github.com/ducnpdev/godev-kit/proto/gen/go/orderv1"
	paymentv1 "github.com/ducnpdev/godev-kit/proto/gen/go/paymentv1"
	productv1 "github.com/ducnpdev/godev-kit/proto/gen/go/productv1"
	userv1 "github.com/ducnpdev/godev-kit/proto/gen/go/userv1"
	v1 "github.com/ducnpdev/godev-kit/services/gateway/internal/controller/http/v1"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// --- gRPC client stubs (router tests only hit user auth routes) ---

type stubUserClient struct {
	register func(ctx context.Context, in *userv1.RegisterRequest, _ ...grpc.CallOption) (*userv1.RegisterResponse, error)
	login    func(ctx context.Context, in *userv1.LoginRequest, _ ...grpc.CallOption) (*userv1.LoginResponse, error)
	refresh  func(ctx context.Context, in *userv1.RefreshRequest, _ ...grpc.CallOption) (*userv1.LoginResponse, error)
	getByID  func(ctx context.Context, in *userv1.GetUserRequest, _ ...grpc.CallOption) (*userv1.UserResponse, error)
}

func (s *stubUserClient) Register(ctx context.Context, in *userv1.RegisterRequest, o ...grpc.CallOption) (*userv1.RegisterResponse, error) {
	if s.register != nil {
		return s.register(ctx, in, o...)
	}
	return nil, status.Error(codes.Unimplemented, "Register")
}

func (s *stubUserClient) Login(ctx context.Context, in *userv1.LoginRequest, o ...grpc.CallOption) (*userv1.LoginResponse, error) {
	if s.login != nil {
		return s.login(ctx, in, o...)
	}
	return nil, status.Error(codes.Unimplemented, "Login")
}

func (s *stubUserClient) RefreshToken(ctx context.Context, in *userv1.RefreshRequest, o ...grpc.CallOption) (*userv1.LoginResponse, error) {
	if s.refresh != nil {
		return s.refresh(ctx, in, o...)
	}
	return nil, status.Error(codes.Unimplemented, "RefreshToken")
}

func (s *stubUserClient) GetUserByID(ctx context.Context, in *userv1.GetUserRequest, o ...grpc.CallOption) (*userv1.UserResponse, error) {
	if s.getByID != nil {
		return s.getByID(ctx, in, o...)
	}
	return nil, status.Error(codes.Unimplemented, "GetUserByID")
}

var errNotUsedInTest = status.Error(codes.Unimplemented, "not used in router test")

type stubProduct struct{}

func (stubProduct) CreateProduct(context.Context, *productv1.CreateProductRequest, ...grpc.CallOption) (*productv1.ProductResponse, error) {
	return nil, errNotUsedInTest
}

func (stubProduct) GetProduct(context.Context, *productv1.GetProductRequest, ...grpc.CallOption) (*productv1.ProductResponse, error) {
	return nil, errNotUsedInTest
}

func (stubProduct) ListProducts(context.Context, *productv1.ListProductsRequest, ...grpc.CallOption) (*productv1.ListProductsResponse, error) {
	return nil, errNotUsedInTest
}

func (stubProduct) UpdateProduct(context.Context, *productv1.UpdateProductRequest, ...grpc.CallOption) (*productv1.ProductResponse, error) {
	return nil, errNotUsedInTest
}

func (stubProduct) DeleteProduct(context.Context, *productv1.DeleteProductRequest, ...grpc.CallOption) (*productv1.EmptyResponse, error) {
	return nil, errNotUsedInTest
}

type stubOrder struct{}

func (stubOrder) CreateOrder(context.Context, *orderv1.CreateOrderRequest, ...grpc.CallOption) (*orderv1.OrderResponse, error) {
	return nil, errNotUsedInTest
}

func (stubOrder) GetOrderByID(context.Context, *orderv1.GetOrderByIDRequest, ...grpc.CallOption) (*orderv1.OrderResponse, error) {
	return nil, errNotUsedInTest
}

func (stubOrder) ListOrdersByUser(context.Context, *orderv1.ListOrdersByUserRequest, ...grpc.CallOption) (*orderv1.ListOrdersResponse, error) {
	return nil, errNotUsedInTest
}

func (stubOrder) UpdateOrderStatus(context.Context, *orderv1.UpdateOrderStatusRequest, ...grpc.CallOption) (*orderv1.EmptyResponse, error) {
	return nil, errNotUsedInTest
}

type stubPayment struct{}

func (stubPayment) CreatePayment(context.Context, *paymentv1.CreatePaymentRequest, ...grpc.CallOption) (*paymentv1.PaymentResponse, error) {
	return nil, errNotUsedInTest
}

func (stubPayment) GetPaymentByOrderID(context.Context, *paymentv1.GetPaymentByOrderIDRequest, ...grpc.CallOption) (*paymentv1.PaymentResponse, error) {
	return nil, errNotUsedInTest
}

func (stubPayment) InitiateCheckout(context.Context, *paymentv1.InitiateCheckoutRequest, ...grpc.CallOption) (*paymentv1.InitiateCheckoutResponse, error) {
	return nil, errNotUsedInTest
}

func (stubPayment) HandleWebhook(context.Context, *paymentv1.WebhookRequest, ...grpc.CallOption) (*paymentv1.WebhookResponse, error) {
	return nil, errNotUsedInTest
}

func discardZlog() zerolog.Logger {
	return zerolog.New(io.Discard)
}

func newTestRouter(t *testing.T, user *stubUserClient) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	z := discardZlog()
	lg := v1.NewController(
		user,
		stubProduct{},
		stubOrder{},
		stubPayment{},
		z,
	)
	return NewRouter(RouterConfig{
		JWTSecret:          "test-jwt-secret-router",
		RedisClient:        nil,
		RequestsPerSecond:  10,
		BurstSize:          20,
		RateLimiterEnabled: false,
		AllowedOrigins:     []string{"*"},
		Timeout:            10 * time.Second,
		Logger:             z,
	}, lg)
}

func TestNewRouter_Health(t *testing.T) {
	router := newTestRouter(t, &stubUserClient{})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	require.Equal(t, "ok", body["status"])
}

func TestNewRouter_UsersMe_MissingAuth(t *testing.T) {
	router := newTestRouter(t, &stubUserClient{getByID: func(_ context.Context, _ *userv1.GetUserRequest, _ ...grpc.CallOption) (*userv1.UserResponse, error) {
		return &userv1.UserResponse{Id: 1, FullName: "A", Email: "a@a.com", CreatedAt: "2020-01-01T00:00:00Z"}, nil
	}})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestNewRouter_UsersMe_WithJWT(t *testing.T) {
	secret := "test-jwt-secret-router"
	router := newTestRouter(t, &stubUserClient{getByID: func(_ context.Context, in *userv1.GetUserRequest, _ ...grpc.CallOption) (*userv1.UserResponse, error) {
		require.Equal(t, int64(42), in.UserId)
		return &userv1.UserResponse{Id: 42, FullName: "U", Email: "u@u.com", CreatedAt: "2020-01-01T00:00:00Z"}, nil
	}})

	pair, err := auth.GenerateTokenPair(secret, 42, "user", 15*time.Minute, 24*time.Hour)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var u map[string]interface{}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&u))
	require.EqualValues(t, 42, u["id"])
	require.Equal(t, "u@u.com", u["email"])
}

func TestNewRouter_Register_grpcErrorMapped(t *testing.T) {
	router := newTestRouter(t, &stubUserClient{
		register: func(_ context.Context, _ *userv1.RegisterRequest, _ ...grpc.CallOption) (*userv1.RegisterResponse, error) {
			return nil, status.Error(codes.AlreadyExists, "email in use")
		},
	})

	body := `{"full_name":"Name","email":"a@a.com","password":"password1"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusConflict, w.Code)
	var prob map[string]interface{}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&prob))
	require.Equal(t, "email in use", prob["detail"])
}
