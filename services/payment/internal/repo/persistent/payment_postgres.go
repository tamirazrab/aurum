package persistent

import (
	"context"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/pkg/postgres"
	"github.com/ducnpdev/godev-kit/services/payment/internal/entity"
	"github.com/jackc/pgx/v5"
)

// PaymentPostgresRepo implements repo.PaymentRepo. The UNIQUE(order_id)
// constraint ensures idempotent payment creation.
type PaymentPostgresRepo struct {
	*postgres.Postgres
}

func NewPaymentPostgresRepo(pg *postgres.Postgres) *PaymentPostgresRepo {
	return &PaymentPostgresRepo{pg}
}

func (r *PaymentPostgresRepo) Create(ctx context.Context, payment entity.Payment) (*entity.Payment, error) {
	sql, args, err := r.Builder.
		Insert("payments").
		Columns("order_id", "user_id", "amount", "currency", "status").
		Values(payment.OrderID, payment.UserID, payment.Amount, payment.Currency, payment.Status).
		Suffix("RETURNING id, order_id, user_id, amount, currency, status, stripe_session_id, stripe_payment_intent, created_at, paid_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("PaymentPostgresRepo - Create - Builder: %w", err)
	}

	var result entity.Payment
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&result.ID, &result.OrderID, &result.UserID, &result.Amount,
		&result.Currency, &result.Status, &result.StripeSessionID,
		&result.StripePaymentIntent, &result.CreatedAt, &result.PaidAt,
	)
	if err != nil {
		return nil, fmt.Errorf("PaymentPostgresRepo - Create - QueryRow: %w", err)
	}
	return &result, nil
}

func (r *PaymentPostgresRepo) GetByOrderID(ctx context.Context, orderID int64) (*entity.Payment, error) {
	sql, args, err := r.Builder.
		Select("id", "order_id", "user_id", "amount", "currency", "status",
			"stripe_session_id", "stripe_payment_intent", "created_at", "paid_at").
		From("payments").
		Where(squirrel.Eq{"order_id": orderID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("PaymentPostgresRepo - GetByOrderID - Builder: %w", err)
	}

	var p entity.Payment
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&p.ID, &p.OrderID, &p.UserID, &p.Amount, &p.Currency, &p.Status,
		&p.StripeSessionID, &p.StripePaymentIntent, &p.CreatedAt, &p.PaidAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errutil.Wrap(errutil.ErrNotFound, "payment for order %d", orderID)
		}
		return nil, fmt.Errorf("PaymentPostgresRepo - GetByOrderID - QueryRow: %w", err)
	}
	return &p, nil
}

func (r *PaymentPostgresRepo) GetByStripeSessionID(ctx context.Context, sessionID string) (*entity.Payment, error) {
	sql, args, err := r.Builder.
		Select("id", "order_id", "user_id", "amount", "currency", "status",
			"stripe_session_id", "stripe_payment_intent", "created_at", "paid_at").
		From("payments").
		Where(squirrel.Eq{"stripe_session_id": sessionID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("PaymentPostgresRepo - GetByStripeSessionID - Builder: %w", err)
	}

	var p entity.Payment
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&p.ID, &p.OrderID, &p.UserID, &p.Amount, &p.Currency, &p.Status,
		&p.StripeSessionID, &p.StripePaymentIntent, &p.CreatedAt, &p.PaidAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errutil.Wrap(errutil.ErrNotFound, "payment with session %s", sessionID)
		}
		return nil, fmt.Errorf("PaymentPostgresRepo - GetByStripeSessionID - QueryRow: %w", err)
	}
	return &p, nil
}

func (r *PaymentPostgresRepo) UpdateStatus(ctx context.Context, paymentID int64, status entity.PaymentStatus, stripePaymentIntent string) error {
	builder := r.Builder.
		Update("payments").
		Set("status", status).
		Where(squirrel.Eq{"id": paymentID})

	if stripePaymentIntent != "" {
		builder = builder.Set("stripe_payment_intent", stripePaymentIntent)
	}

	sql, args, err := builder.ToSql()
	if err != nil {
		return fmt.Errorf("PaymentPostgresRepo - UpdateStatus - Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("PaymentPostgresRepo - UpdateStatus - Exec: %w", err)
	}
	return nil
}

func (r *PaymentPostgresRepo) UpdateStripeSession(ctx context.Context, paymentID int64, sessionID, checkoutURL string) error {
	sql, args, err := r.Builder.
		Update("payments").
		Set("stripe_session_id", sessionID).
		Set("status", entity.PaymentStatusProcessing).
		Where(squirrel.Eq{"id": paymentID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("PaymentPostgresRepo - UpdateStripeSession - Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("PaymentPostgresRepo - UpdateStripeSession - Exec: %w", err)
	}
	return nil
}

func (r *PaymentPostgresRepo) MarkAsPaid(ctx context.Context, paymentID int64, stripePaymentIntent string) error {
	now := time.Now()
	sql, args, err := r.Builder.
		Update("payments").
		Set("status", entity.PaymentStatusPaid).
		Set("stripe_payment_intent", stripePaymentIntent).
		Set("paid_at", now).
		Where(squirrel.Eq{"id": paymentID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("PaymentPostgresRepo - MarkAsPaid - Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("PaymentPostgresRepo - MarkAsPaid - Exec: %w", err)
	}
	return nil
}
