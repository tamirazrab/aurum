package v1

import (
	"context"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/orderv1"
	"github.com/ducnpdev/godev-kit/services/order/internal/entity"
	"github.com/ducnpdev/godev-kit/services/order/internal/usecase"
	"github.com/rs/zerolog"
)

// OrderHandler implements the gRPC OrderServiceServer interface.
type OrderHandler struct {
	pb.UnimplementedOrderServiceServer
	orderUseCase usecase.OrderUseCase
	logger       zerolog.Logger
}

func NewOrderHandler(orderUseCase usecase.OrderUseCase, logger zerolog.Logger) *OrderHandler {
	return &OrderHandler{orderUseCase: orderUseCase, logger: logger}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.OrderResponse, error) {
	items := make([]entity.OrderItemInput, len(req.Items))
	for i, item := range req.Items {
		items[i] = entity.OrderItemInput{ProductID: item.ProductId, Quantity: item.Quantity}
	}

	order, err := h.orderUseCase.CreateOrder(ctx, entity.CreateOrderInput{
		UserID: req.UserId, Items: items,
	})
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return toOrderResponse(order), nil
}

func (h *OrderHandler) GetOrderByID(ctx context.Context, req *pb.GetOrderByIDRequest) (*pb.OrderResponse, error) {
	order, err := h.orderUseCase.GetOrderByID(ctx, req.OrderId, req.UserId)
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return toOrderResponse(order), nil
}

func (h *OrderHandler) ListOrdersByUser(ctx context.Context, req *pb.ListOrdersByUserRequest) (*pb.ListOrdersResponse, error) {
	result, err := h.orderUseCase.ListOrdersByUser(ctx, req.UserId, req.Page, req.PageSize)
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}

	orders := make([]*pb.OrderResponse, len(result.Orders))
	for i, o := range result.Orders {
		orders[i] = toOrderResponse(&o)
	}
	return &pb.ListOrdersResponse{
		Orders: orders, TotalCount: result.TotalCount, Page: result.Page, TotalPages: result.TotalPages,
	}, nil
}

func (h *OrderHandler) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.EmptyResponse, error) {
	if err := h.orderUseCase.UpdateOrderStatus(ctx, req.OrderId, entity.OrderStatus(req.Status)); err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return &pb.EmptyResponse{}, nil
}

func toOrderResponse(o *entity.Order) *pb.OrderResponse {
	items := make([]*pb.OrderItemResponse, len(o.Items))
	for i, item := range o.Items {
		items[i] = &pb.OrderItemResponse{
			Id: item.ID, ProductId: item.ProductID, Quantity: item.Quantity, UnitPrice: item.UnitPrice,
		}
	}
	return &pb.OrderResponse{
		Id: o.ID, UserId: o.UserID, TotalPrice: o.TotalPrice,
		Status: string(o.Status), Items: items,
		CreatedAt: o.CreatedAt.Format(time.RFC3339),
		UpdatedAt: o.UpdatedAt.Format(time.RFC3339),
	}
}
