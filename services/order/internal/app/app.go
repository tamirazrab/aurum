package app

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/kafka"
	"github.com/ducnpdev/godev-kit/pkg/logger"
	pkgotel "github.com/ducnpdev/godev-kit/pkg/otel"
	"github.com/ducnpdev/godev-kit/pkg/postgres"
	"github.com/ducnpdev/godev-kit/services/order/config"
	grpcController "github.com/ducnpdev/godev-kit/services/order/internal/controller/grpc"
	"github.com/ducnpdev/godev-kit/services/order/internal/repo/grpcclient"
	"github.com/ducnpdev/godev-kit/services/order/internal/repo/persistent"
	orderUC "github.com/ducnpdev/godev-kit/services/order/internal/usecase/order"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// Run initializes all dependencies, starts the outbox relay, and launches
// the order gRPC server.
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

	productClient, err := grpcclient.NewProductGRPCClient(cfg.Product.GRPCAddress)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - NewProductGRPCClient: %w", err))
	}
	defer productClient.Close()

	txManager := persistent.NewPgxTxManager(pg.Pool)
	orderRepo := persistent.NewOrderPostgresRepo(pg)
	outboxRepo := persistent.NewOutboxPostgresRepo()
	orderUseCase := orderUC.New(txManager, orderRepo, outboxRepo, productClient, l.Zerolog())

	outboxRelay := kafka.NewOutboxRelay(pg.Pool, cfg.Kafka.Brokers, l.Zerolog(), kafka.OutboxRelayConfig{
		TopicResolver: func(eventType string) string { return eventType },
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := outboxRelay.Start(ctx); err != nil {
			l.Error(fmt.Errorf("app - Run - outboxRelay.Start: %w", err))
		}
	}()

	grpcServer := pkgotel.NewGRPCServerWithOTel()
	grpcController.NewRouter(grpcServer, orderUseCase, l.Zerolog())

	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthSrv)
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	listener, err := net.Listen("tcp", cfg.GRPC.Port)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - net.Listen: %w", err))
	}

	go func() {
		l.Info("order service gRPC server started on %s", cfg.GRPC.Port)
		if err := grpcServer.Serve(listener); err != nil {
			l.Fatal(fmt.Errorf("app - Run - grpcServer.Serve: %w", err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	l.Info("shutting down order service...")
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	cancel()
	grpcServer.GracefulStop()
}
