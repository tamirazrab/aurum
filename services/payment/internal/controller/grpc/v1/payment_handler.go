package v1

import (
	"context"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/paymentv1"
	"github.com/ducnpdev/godev-kit/services/payment/internal/entity"
	"github.com/ducnpdev/godev-kit/services/payment/internal/usecase"
	"github.com/rs/zerolog"
)

// PaymentHandler implements the gRPC PaymentServiceServer interface.
type PaymentHandler struct {
	pb.UnimplementedPaymentServiceServer
	paymentUseCase usecase.PaymentUseCase
	logger         zerolog.Logger
}

func NewPaymentHandler(paymentUseCase usecase.PaymentUseCase, logger zerolog.Logger) *PaymentHandler {
	return &PaymentHandler{paymentUseCase: paymentUseCase, logger: logger}
}

func (h *PaymentHandler) CreatePayment(ctx context.Context, req *pb.CreatePaymentRequest) (*pb.PaymentResponse, error) {
	payment, err := h.paymentUseCase.CreatePayment(ctx, entity.CreatePaymentInput{
		OrderID: req.OrderId, UserID: req.UserId, Amount: req.Amount, Currency: req.Currency,
	})
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return toPaymentResponse(payment), nil
}

func (h *PaymentHandler) GetPaymentByOrderID(ctx context.Context, req *pb.GetPaymentByOrderIDRequest) (*pb.PaymentResponse, error) {
	payment, err := h.paymentUseCase.GetByOrderID(ctx, req.OrderId, req.UserId)
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return toPaymentResponse(payment), nil
}

func (h *PaymentHandler) InitiateCheckout(ctx context.Context, req *pb.InitiateCheckoutRequest) (*pb.InitiateCheckoutResponse, error) {
	session, err := h.paymentUseCase.InitiateCheckout(ctx, req.OrderId, req.UserId, req.CustomerEmail, req.SuccessUrl, req.CancelUrl)
	if err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}

	return &pb.InitiateCheckoutResponse{
		PaymentId:   session.PaymentID,
		CheckoutUrl: session.CheckoutURL,
		SessionId:   session.SessionID,
		Status:      string(session.Status),
	}, nil
}

func (h *PaymentHandler) HandleWebhook(ctx context.Context, req *pb.WebhookRequest) (*pb.WebhookResponse, error) {
	if err := h.paymentUseCase.HandleStripeWebhook(ctx, req.RawBody, req.Signature); err != nil {
		return nil, errutil.ToGRPCStatus(err)
	}
	return &pb.WebhookResponse{Received: true}, nil
}

func toPaymentResponse(p *entity.Payment) *pb.PaymentResponse {
	resp := &pb.PaymentResponse{
		Id: p.ID, OrderId: p.OrderID, UserId: p.UserID,
		Amount: p.Amount, Currency: p.Currency, Status: string(p.Status),
		StripeSessionId:     p.StripeSessionID,
		StripePaymentIntent: p.StripePaymentIntent,
		CreatedAt:           p.CreatedAt.Format(time.RFC3339),
	}
	if p.PaidAt != nil {
		resp.PaidAt = p.PaidAt.Format(time.RFC3339)
	}
	return resp
}
