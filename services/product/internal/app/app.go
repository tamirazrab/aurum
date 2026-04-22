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
	"github.com/ducnpdev/godev-kit/pkg/redis"
	"github.com/ducnpdev/godev-kit/services/product/config"
	grpcController "github.com/ducnpdev/godev-kit/services/product/internal/controller/grpc"
	"github.com/ducnpdev/godev-kit/services/product/internal/repo/persistent"
	productUC "github.com/ducnpdev/godev-kit/services/product/internal/usecase/product"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// Run initializes all dependencies and starts the product gRPC server.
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

	redisClient, err := redis.New(cfg.Redis.URL)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - redis.New: %w", err))
	}
	defer redisClient.Close()

	productRepo := persistent.NewProductPostgresRepo(pg)
	productCache := persistent.NewProductRedisCache(redisClient.Client())
	productUseCase := productUC.New(productRepo, productCache, l.Zerolog())

	grpcServer := pkgotel.NewGRPCServerWithOTel()
	grpcController.NewRouter(grpcServer, productUseCase, l.Zerolog())

	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthSrv)
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	listener, err := net.Listen("tcp", cfg.GRPC.Port)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - net.Listen: %w", err))
	}

	go func() {
		l.Info("product service gRPC server started on %s", cfg.GRPC.Port)
		if err := grpcServer.Serve(listener); err != nil {
			l.Fatal(fmt.Errorf("app - Run - grpcServer.Serve: %w", err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	l.Info("shutting down product service...")
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	grpcServer.GracefulStop()
}
