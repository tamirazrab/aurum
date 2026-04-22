package grpcclient

import (
	"context"
	"fmt"

	"github.com/ducnpdev/godev-kit/pkg/circuitbreaker"
	pkgotel "github.com/ducnpdev/godev-kit/pkg/otel"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/productv1"
	"github.com/ducnpdev/godev-kit/services/order/internal/repo"
	"github.com/sony/gobreaker"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ProductGRPCClient implements repo.ProductServiceClient by calling the
// product service via gRPC. A circuit breaker protects against cascading
// failures when the product service is unavailable.
type ProductGRPCClient struct {
	conn   *grpc.ClientConn
	client pb.ProductServiceClient
	cb     *gobreaker.CircuitBreaker
}

func NewProductGRPCClient(address string) (*ProductGRPCClient, error) {
	dialOpts := append(
		pkgotel.GRPCDialOptionsWithOTel(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	conn, err := grpc.NewClient(address, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("ProductGRPCClient - grpc.NewClient(%s): %w", address, err)
	}

	cb := circuitbreaker.New("product-service", circuitbreaker.DefaultConfig())

	return &ProductGRPCClient{
		conn:   conn,
		client: pb.NewProductServiceClient(conn),
		cb:     cb,
	}, nil
}

func (c *ProductGRPCClient) Close() error {
	return c.conn.Close()
}

func (c *ProductGRPCClient) GetProduct(ctx context.Context, productID int64) (*repo.ProductInfo, error) {
	result, err := c.cb.Execute(func() (interface{}, error) {
		resp, err := c.client.GetProduct(ctx, &pb.GetProductRequest{ProductId: productID})
		if err != nil {
			return nil, fmt.Errorf("ProductGRPCClient - GetProduct(%d): %w", productID, err)
		}
		return &repo.ProductInfo{
			ID: resp.Id, Name: resp.Name, Price: resp.Price, Stock: resp.Stock,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*repo.ProductInfo), nil
}
