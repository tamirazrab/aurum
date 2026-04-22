package config

import (
	"testing"
)

func TestServicesGRPC_EnvOverride(t *testing.T) {
	t.Chdir("..") // config file is services/gateway/config/config.yaml; test cwd is package dir

	t.Setenv("SERVICES_USER_GRPC", "user-service:50051")
	t.Setenv("SERVICES_PRODUCT_GRPC", "product-service:50052")
	t.Setenv("SERVICES_ORDER_GRPC", "order-service:50053")
	t.Setenv("SERVICES_PAYMENT_GRPC", "payment-service:50054")

	cfg, err := NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Services.UserGRPC != "user-service:50051" {
		t.Fatalf("UserGRPC: got %q want user-service:50051", cfg.Services.UserGRPC)
	}
	if cfg.Services.ProductGRPC != "product-service:50052" {
		t.Fatalf("ProductGRPC: got %q", cfg.Services.ProductGRPC)
	}
	if cfg.Services.OrderGRPC != "order-service:50053" {
		t.Fatalf("OrderGRPC: got %q", cfg.Services.OrderGRPC)
	}
	if cfg.Services.PaymentGRPC != "payment-service:50054" {
		t.Fatalf("PaymentGRPC: got %q", cfg.Services.PaymentGRPC)
	}
}
