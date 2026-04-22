package payment_test

import (
	"context"
	"testing"
	"time"
	"errors"

	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/services/payment/internal/entity"
	"github.com/ducnpdev/godev-kit/services/payment/internal/repo"
	paymentUC "github.com/ducnpdev/godev-kit/services/payment/internal/usecase/payment"
	"github.com/rs/zerolog"
)

type mockPaymentRepo struct {
	payments map[int64]*entity.Payment
	byOrder  map[int64]*entity.Payment
	nextID   int64
}

func newMockPaymentRepo() *mockPaymentRepo {
	return &mockPaymentRepo{
		payments: make(map[int64]*entity.Payment),
		byOrder:  make(map[int64]*entity.Payment),
		nextID:   1,
	}
}

func (m *mockPaymentRepo) Create(_ context.Context, payment entity.Payment) (*entity.Payment, error) {
	payment.ID = m.nextID
	m.nextID++
	payment.CreatedAt = time.Now()
	m.payments[payment.ID] = &payment
	m.byOrder[payment.OrderID] = &payment
	return &payment, nil
}

func (m *mockPaymentRepo) GetByOrderID(_ context.Context, orderID int64) (*entity.Payment, error) {
	p, ok := m.byOrder[orderID]
	if !ok {
		return nil, errutil.ErrNotFound
	}
	return p, nil
}

func (m *mockPaymentRepo) GetByStripeSessionID(_ context.Context, sessionID string) (*entity.Payment, error) {
	for _, p := range m.payments {
		if p.StripeSessionID == sessionID {
			return p, nil
		}
	}
	return nil, errutil.ErrNotFound
}

func (m *mockPaymentRepo) UpdateStatus(_ context.Context, paymentID int64, status entity.PaymentStatus, _ string) error {
	p, ok := m.payments[paymentID]
	if !ok {
		return errutil.ErrNotFound
	}
	p.Status = status
	return nil
}

func (m *mockPaymentRepo) UpdateStripeSession(_ context.Context, paymentID int64, sessionID, _ string) error {
	p, ok := m.payments[paymentID]
	if !ok {
		return errutil.ErrNotFound
	}
	p.StripeSessionID = sessionID
	p.Status = entity.PaymentStatusProcessing
	return nil
}

func (m *mockPaymentRepo) MarkAsPaid(_ context.Context, paymentID int64, intent string) error {
	p, ok := m.payments[paymentID]
	if !ok {
		return errutil.ErrNotFound
	}
	p.Status = entity.PaymentStatusPaid
	p.StripePaymentIntent = intent
	return nil
}

type mockGateway struct{}

func (m *mockGateway) CreateCheckoutSession(_ context.Context, _ repo.CheckoutParams) (*repo.CheckoutResult, error) {
	return &repo.CheckoutResult{SessionID: "sess_123", CheckoutURL: "https://checkout.stripe.com/sess_123"}, nil
}

func (m *mockGateway) VerifyWebhookSignature(_ []byte, _ string) (*repo.WebhookEvent, error) {
	return &repo.WebhookEvent{
		Type:            "checkout.session.completed",
		SessionID:       "sess_123",
		PaymentIntentID: "pi_456",
	}, nil
}

type mockOrderClient struct{}

func (m *mockOrderClient) UpdateOrderStatus(_ context.Context, _ int64, _ string) error {
	return nil
}

func TestCreatePayment_Success(t *testing.T) {
	paymentRepo := newMockPaymentRepo()
	uc := paymentUC.New(paymentRepo, &mockGateway{}, &mockOrderClient{}, zerolog.Nop())

	payment, err := uc.CreatePayment(context.Background(), entity.CreatePaymentInput{
		OrderID: 1, UserID: 42, Amount: 99.99, Currency: "usd",
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if payment.OrderID != 1 {
		t.Fatalf("expected order_id 1, got %d", payment.OrderID)
	}
	if payment.Status != entity.PaymentStatusPending {
		t.Fatalf("expected status pending, got %s", payment.Status)
	}
}

func TestCreatePayment_Idempotent(t *testing.T) {
	paymentRepo := newMockPaymentRepo()
	uc := paymentUC.New(paymentRepo, &mockGateway{}, &mockOrderClient{}, zerolog.Nop())

	first, _ := uc.CreatePayment(context.Background(), entity.CreatePaymentInput{
		OrderID: 1, UserID: 42, Amount: 99.99, Currency: "usd",
	})

	second, err := uc.CreatePayment(context.Background(), entity.CreatePaymentInput{
		OrderID: 1, UserID: 42, Amount: 99.99, Currency: "usd",
	})

	if err != nil {
		t.Fatalf("expected no error on idempotent create, got: %v", err)
	}
	if first.ID != second.ID {
		t.Fatalf("expected same payment ID %d, got %d", first.ID, second.ID)
	}
}

func TestGetByOrderID_IDOR_Prevention(t *testing.T) {
	paymentRepo := newMockPaymentRepo()
	uc := paymentUC.New(paymentRepo, &mockGateway{}, &mockOrderClient{}, zerolog.Nop())

	_, _ = uc.CreatePayment(context.Background(), entity.CreatePaymentInput{
		OrderID: 1, UserID: 42, Amount: 99.99, Currency: "usd",
	})

	_, err := uc.GetByOrderID(context.Background(), 1, 99) // wrong user
	if !errors.Is(err, errutil.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for IDOR, got: %v", err)
	}
}

func TestInitiateCheckout_PersistsSessionID(t *testing.T) {
	paymentRepo := newMockPaymentRepo()
	uc := paymentUC.New(paymentRepo, &mockGateway{}, &mockOrderClient{}, zerolog.Nop())

	_, _ = uc.CreatePayment(context.Background(), entity.CreatePaymentInput{
		OrderID: 1, UserID: 42, Amount: 99.99, Currency: "usd",
	})

	session, err := uc.InitiateCheckout(context.Background(), 1, 42, "test@example.com",
		"http://success", "http://cancel")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if session.SessionID != "sess_123" {
		t.Fatalf("expected session_id sess_123, got %s", session.SessionID)
	}
	if session.Status != entity.PaymentStatusProcessing {
		t.Fatalf("expected status processing, got %s", session.Status)
	}

	p := paymentRepo.payments[1]
	if p.StripeSessionID != "sess_123" {
		t.Fatalf("stripe_session_id not persisted: %s", p.StripeSessionID)
	}
}

func TestInitiateCheckout_IDOR(t *testing.T) {
	paymentRepo := newMockPaymentRepo()
	uc := paymentUC.New(paymentRepo, &mockGateway{}, &mockOrderClient{}, zerolog.Nop())

	_, _ = uc.CreatePayment(context.Background(), entity.CreatePaymentInput{
		OrderID: 1, UserID: 42, Amount: 99.99, Currency: "usd",
	})

	_, err := uc.InitiateCheckout(context.Background(), 1, 99, "test@example.com",
		"http://success", "http://cancel")
	if !errors.Is(err, errutil.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for IDOR, got: %v", err)
	}
}

func TestHandleStripeWebhook_CompletesPayment(t *testing.T) {
	paymentRepo := newMockPaymentRepo()
	uc := paymentUC.New(paymentRepo, &mockGateway{}, &mockOrderClient{}, zerolog.Nop())

	_, _ = uc.CreatePayment(context.Background(), entity.CreatePaymentInput{
		OrderID: 1, UserID: 42, Amount: 99.99, Currency: "usd",
	})

	_ = paymentRepo.UpdateStripeSession(context.Background(), 1, "sess_123", "")

	err := uc.HandleStripeWebhook(context.Background(), []byte("body"), "sig")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	p := paymentRepo.payments[1]
	if p.Status != entity.PaymentStatusPaid {
		t.Fatalf("expected paid status, got %s", p.Status)
	}
	if p.StripePaymentIntent != "pi_456" {
		t.Fatalf("expected payment intent pi_456, got %s", p.StripePaymentIntent)
	}
}
