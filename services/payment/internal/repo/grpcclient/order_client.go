package grpcclient

import (
	"context"
	"fmt"

	"github.com/ducnpdev/godev-kit/pkg/circuitbreaker"
	pkgotel "github.com/ducnpdev/godev-kit/pkg/otel"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/orderv1"
	"github.com/sony/gobreaker"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// OrderGRPCClient implements repo.OrderServiceClient by calling the
// order service via gRPC to update order status after payment. A circuit
// breaker protects against cascading failures.
type OrderGRPCClient struct {
	conn   *grpc.ClientConn
	client pb.OrderServiceClient
	cb     *gobreaker.CircuitBreaker
}

func NewOrderGRPCClient(address string) (*OrderGRPCClient, error) {
	dialOpts := append(
		pkgotel.GRPCDialOptionsWithOTel(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	conn, err := grpc.NewClient(address, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("OrderGRPCClient - grpc.NewClient(%s): %w", address, err)
	}

	cb := circuitbreaker.New("order-service", circuitbreaker.DefaultConfig())

	return &OrderGRPCClient{conn: conn, client: pb.NewOrderServiceClient(conn), cb: cb}, nil
}

func (c *OrderGRPCClient) Close() error {
	return c.conn.Close()
}

func (c *OrderGRPCClient) UpdateOrderStatus(ctx context.Context, orderID int64, status string) error {
	_, err := c.cb.Execute(func() (interface{}, error) {
		_, err := c.client.UpdateOrderStatus(ctx, &pb.UpdateOrderStatusRequest{
			OrderId: orderID, Status: status,
		})
		if err != nil {
			return nil, fmt.Errorf("OrderGRPCClient - UpdateOrderStatus(%d, %s): %w", orderID, status, err)
		}
		return nil, nil
	})
	return err
}
