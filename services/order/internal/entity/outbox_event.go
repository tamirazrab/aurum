package entity

import (
	"encoding/json"
	"time"
)

// OutboxEvent represents an event stored in the transactional outbox table.
// It is written inside the same database transaction as the order, guaranteeing
// that the event is published if and only if the order is committed.
type OutboxEvent struct {
	ID            int64           `json:"id"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	EventType     string          `json:"event_type"`
	Payload       json.RawMessage `json:"payload"`
	CreatedAt     time.Time       `json:"created_at"`
	PublishedAt   *time.Time      `json:"published_at,omitempty"`
}

const EventTypeOrderCreated = "order.created"
