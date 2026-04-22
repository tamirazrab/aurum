package app

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/logger"
	pkgotel "github.com/ducnpdev/godev-kit/pkg/otel"
	"github.com/ducnpdev/godev-kit/pkg/postgres"
	"github.com/ducnpdev/godev-kit/services/payment/config"
	grpcController "github.com/ducnpdev/godev-kit/services/payment/internal/controller/grpc"
	"github.com/ducnpdev/godev-kit/services/payment/internal/repo/grpcclient"
	"github.com/ducnpdev/godev-kit/services/payment/internal/repo/persistent"
	stripeGateway "github.com/ducnpdev/godev-kit/services/payment/internal/repo/stripe"
	paymentUC "github.com/ducnpdev/godev-kit/services/payment/internal/usecase/payment"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// Run initializes all dependencies, starts the Kafka consumer, and launches
// the payment gRPC server. Webhooks are received via the API gateway.
func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	if cfg.OTel.Enabled {
		shutdown, err := pkgotel.InitTracerProvider(context.Background(), pkgotel.TracerConfig{
			ServiceName:    cfg.App.Name,
			ServiceVersion: cfg.App.Version,
			CollectorURL:   cfg.OTel.CollectorURL,
			Environment:    cfg.OTel.Environment,
		})
		if err != nil {
			l.Error(fmt.Errorf("app - Run - otel.InitTracerProvider: %w", err))
		} else {
			defer func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = shutdown(ctx)
			}()
		}
	}

	pg, err := postgres.New(cfg.PG.URL, postgres.MaxPoolSize(cfg.PG.PoolMax))
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}
	defer pg.Close()

	orderClient, err := grpcclient.NewOrderGRPCClient(cfg.Order.GRPCAddress)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - NewOrderGRPCClient: %w", err))
	}
	defer orderClient.Close()

	paymentRepo := persistent.NewPaymentPostgresRepo(pg)
	gateway := stripeGateway.NewGateway(cfg.Stripe.SecretKey, cfg.Stripe.WebhookSecret)
	paymentUseCase := paymentUC.New(paymentRepo, gateway, orderClient, l.Zerolog())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := paymentUC.StartOrderCreatedConsumer(
			ctx, cfg.Kafka.Brokers, cfg.Kafka.OrderTopic, cfg.Kafka.ConsumerGroup,
			paymentUseCase, l.Zerolog(),
		); err != nil {
			l.Error(fmt.Errorf("app - Run - StartOrderCreatedConsumer: %w", err))
		}
	}()

	grpcServer := pkgotel.NewGRPCServerWithOTel()
	grpcController.NewRouter(grpcServer, paymentUseCase, l.Zerolog())

	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthSrv)
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	listener, err := net.Listen("tcp", cfg.GRPC.Port)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - net.Listen: %w", err))
	}

	go func() {
		l.Info("payment service gRPC server started on %s", cfg.GRPC.Port)
		if err := grpcServer.Serve(listener); err != nil {
			l.Fatal(fmt.Errorf("app - Run - grpcServer.Serve: %w", err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	l.Info("shutting down payment service...")
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	cancel()
	grpcServer.GracefulStop()
}
