package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/logger"
	"github.com/ducnpdev/godev-kit/services/gateway/config"
	httpRouter "github.com/ducnpdev/godev-kit/services/gateway/internal/controller/http"
	v1 "github.com/ducnpdev/godev-kit/services/gateway/internal/controller/http/v1"

	pkgotel "github.com/ducnpdev/godev-kit/pkg/otel"
	orderv1 "github.com/ducnpdev/godev-kit/proto/gen/go/orderv1"
	paymentv1 "github.com/ducnpdev/godev-kit/proto/gen/go/paymentv1"
	productv1 "github.com/ducnpdev/godev-kit/proto/gen/go/productv1"
	userv1 "github.com/ducnpdev/godev-kit/proto/gen/go/userv1"

	"github.com/go-redis/redis/v8"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Run initializes all gRPC clients, middleware, and starts the HTTP server.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	// Redis for rate limiter
	redisOpts, err := redis.ParseURL(cfg.Redis.URL)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - redis.ParseURL: %w", err))
	}
	redisClient := redis.NewClient(redisOpts)
	defer redisClient.Close()

	// gRPC clients to backend services (closed on shutdown)
	userConn := mustDial(l, cfg.Services.UserGRPC)
	defer userConn.Close()
	productConn := mustDial(l, cfg.Services.ProductGRPC)
	defer productConn.Close()
	orderConn := mustDial(l, cfg.Services.OrderGRPC)
	defer orderConn.Close()
	paymentConn := mustDial(l, cfg.Services.PaymentGRPC)
	defer paymentConn.Close()

	controller := v1.NewController(
		userv1.NewAuthServiceClient(userConn),
		productv1.NewProductServiceClient(productConn),
		orderv1.NewOrderServiceClient(orderConn),
		paymentv1.NewPaymentServiceClient(paymentConn),
		l.Zerolog(),
	)

	router := httpRouter.NewRouter(httpRouter.RouterConfig{
		JWTSecret:          cfg.JWT.Secret,
		RedisClient:        redisClient,
		RequestsPerSecond:  cfg.RateLimiter.RequestsPerSecond,
		BurstSize:          cfg.RateLimiter.BurstSize,
		RateLimiterEnabled: cfg.RateLimiter.Enabled,
		AllowedOrigins:     cfg.CORS.AllowedOrigins,
		Timeout:            cfg.HTTP.Timeout,
		Logger:             l.Zerolog(),
	}, controller)

	server := &http.Server{
		Addr:         cfg.HTTP.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: cfg.HTTP.Timeout + 5*time.Second,
	}

	go func() {
		l.Info("api gateway started on %s", cfg.HTTP.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Fatal(fmt.Errorf("app - Run - server.ListenAndServe: %w", err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	l.Info("shutting down api gateway...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		l.Error(fmt.Errorf("app - Run - server.Shutdown: %w", err))
	}
}

func mustDial(l *logger.Logger, address string) *grpc.ClientConn {
	dialOpts := append(
		pkgotel.GRPCDialOptionsWithOTel(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	conn, err := grpc.NewClient(address, dialOpts...)
	if err != nil {
		l.Fatal(fmt.Errorf("app - mustDial(%s): %w", address, err))
	}
	return conn
}
