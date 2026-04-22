// Package kafka - outbox_relay.go implements the Transactional Outbox pattern.
// It polls an outbox_events table for unpublished rows, publishes them to Kafka,
// and marks them as published. This ensures that database writes and event
// publishing are eventually consistent without two-phase commit.
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	kafkago "github.com/segmentio/kafka-go"
)

// OutboxEvent represents a row in the outbox_events table.
type OutboxEvent struct {
	ID            int64           `json:"id"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	EventType     string          `json:"event_type"`
	Payload       json.RawMessage `json:"payload"`
	CreatedAt     time.Time       `json:"created_at"`
	PublishedAt   *time.Time      `json:"published_at,omitempty"`
}

// OutboxRelay polls the outbox_events table and publishes unpublished events
// to Kafka. It runs as a long-lived goroutine and should be started in app.go.
type OutboxRelay struct {
	pool          *pgxpool.Pool
	writer        *kafkago.Writer
	logger        zerolog.Logger
	pollInterval  time.Duration
	batchSize     int
	topicResolver func(eventType string) string
}

// OutboxRelayConfig holds configuration for the outbox relay.
type OutboxRelayConfig struct {
	PollInterval  time.Duration
	BatchSize     int
	TopicResolver func(eventType string) string // maps event_type -> Kafka topic
}

// NewOutboxRelay creates a new outbox relay that polls the database and
// publishes events to Kafka.
func NewOutboxRelay(
	pool *pgxpool.Pool,
	brokers []string,
	logger zerolog.Logger,
	config OutboxRelayConfig,
) *OutboxRelay {
	if config.PollInterval == 0 {
		config.PollInterval = 5 * time.Second
	}
	if config.BatchSize == 0 {
		config.BatchSize = 50
	}
	if config.TopicResolver == nil {
		config.TopicResolver = func(eventType string) string { return eventType }
	}

	writer := &kafkago.Writer{
		Addr:         kafkago.TCP(brokers...),
		Balancer:     &kafkago.LeastBytes{},
		RequiredAcks: kafkago.RequireAll,
		Async:        false,
	}

	return &OutboxRelay{
		pool:          pool,
		writer:        writer,
		logger:        logger,
		pollInterval:  config.PollInterval,
		batchSize:     config.BatchSize,
		topicResolver: config.TopicResolver,
	}
}

// Start begins the polling loop. It blocks until the context is cancelled.
func (r *OutboxRelay) Start(ctx context.Context) error {
	r.logger.Info().
		Dur("poll_interval", r.pollInterval).
		Int("batch_size", r.batchSize).
		Msg("outbox relay started")

	ticker := time.NewTicker(r.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.logger.Info().Msg("outbox relay stopping")
			return r.writer.Close()
		case <-ticker.C:
			if err := r.publishPendingEvents(ctx); err != nil {
				r.logger.Error().Err(err).Msg("outbox relay - publishPendingEvents failed")
			}
		}
	}
}

func (r *OutboxRelay) publishPendingEvents(ctx context.Context) error {
	query := `
		SELECT id, aggregate_type, aggregate_id, event_type, payload, created_at
		FROM outbox_events
		WHERE published_at IS NULL
		ORDER BY id ASC
		LIMIT $1
		FOR UPDATE SKIP LOCKED`

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("outbox relay - begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // rollback is safe after commit

	rows, err := tx.Query(ctx, query, r.batchSize)
	if err != nil {
		return fmt.Errorf("outbox relay - query: %w", err)
	}
	defer rows.Close()

	var events []OutboxEvent
	for rows.Next() {
		var event OutboxEvent
		if err := rows.Scan(
			&event.ID,
			&event.AggregateType,
			&event.AggregateID,
			&event.EventType,
			&event.Payload,
			&event.CreatedAt,
		); err != nil {
			return fmt.Errorf("outbox relay - scan: %w", err)
		}
		events = append(events, event)
	}

	if len(events) == 0 {
		return tx.Commit(ctx)
	}

	var messages []kafkago.Message
	var publishedIDs []int64

	for _, event := range events {
		topic := r.topicResolver(event.EventType)
		messages = append(messages, kafkago.Message{
			Topic: topic,
			Key:   []byte(event.AggregateID),
			Value: event.Payload,
			Time:  event.CreatedAt,
		})
		publishedIDs = append(publishedIDs, event.ID)
	}

	if err := r.writer.WriteMessages(ctx, messages...); err != nil {
		return fmt.Errorf("outbox relay - write messages: %w", err)
	}

	updateQuery := `UPDATE outbox_events SET published_at = NOW() WHERE id = ANY($1)`
	if _, err := tx.Exec(ctx, updateQuery, publishedIDs); err != nil {
		return fmt.Errorf("outbox relay - mark published: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("outbox relay - commit: %w", err)
	}

	r.logger.Info().
		Int("count", len(events)).
		Msg("outbox relay - published events")

	return nil
}
