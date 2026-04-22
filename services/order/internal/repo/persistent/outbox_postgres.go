package persistent

import (
	"context"
	"fmt"

	"github.com/ducnpdev/godev-kit/services/order/internal/entity"
	"github.com/jackc/pgx/v5"
)

// OutboxPostgresRepo implements repo.OutboxRepo. Events are inserted in the
// same transaction as order data to guarantee atomicity between the database
// write and the event.
type OutboxPostgresRepo struct{}

func NewOutboxPostgresRepo() *OutboxPostgresRepo {
	return &OutboxPostgresRepo{}
}

func (r *OutboxPostgresRepo) InsertWithTx(ctx context.Context, tx pgx.Tx, event entity.OutboxEvent) error {
	sql := `INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload) VALUES ($1, $2, $3, $4)`

	_, err := tx.Exec(ctx, sql, event.AggregateType, event.AggregateID, event.EventType, event.Payload)
	if err != nil {
		return fmt.Errorf("OutboxPostgresRepo - InsertWithTx: %w", err)
	}
	return nil
}
