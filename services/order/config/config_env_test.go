package config

import (
	"testing"
)

func TestPG_URL_EnvOverride(t *testing.T) {
	t.Chdir("..")

	t.Setenv("PG_URL", "postgres://postgres:password@postgres:5432/microservice_db?sslmode=disable")
	t.Setenv("REDIS_URL", "redis://redis:6379")
	t.Setenv("KAFKA_BROKERS", "kafka:29092")
	t.Setenv("PRODUCT_GRPC_ADDRESS", "product-service:50052")

	cfg, err := NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	want := "postgres://postgres:password@postgres:5432/microservice_db?sslmode=disable"
	if cfg.PG.URL != want {
		t.Fatalf("PG.URL: got %q want %q", cfg.PG.URL, want)
	}
	if cfg.Redis.URL != "redis://redis:6379" {
		t.Fatalf("Redis.URL: got %q", cfg.Redis.URL)
	}
	if cfg.Product.GRPCAddress != "product-service:50052" {
		t.Fatalf("Product.GRPCAddress: got %q", cfg.Product.GRPCAddress)
	}
	if len(cfg.Kafka.Brokers) < 1 || cfg.Kafka.Brokers[0] != "kafka:29092" {
		t.Fatalf("Kafka.Brokers: got %#v", cfg.Kafka.Brokers)
	}
}
