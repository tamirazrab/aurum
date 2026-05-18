package payment

import (
	"context"
	"encoding/json"

	"github.com/ducnpdev/godev-kit/services/payment/internal/entity"
	"github.com/rs/zerolog"
	"github.com/segmentio/kafka-go"
)

// OrderCreatedEvent is the Kafka message payload for order.created events.
type OrderCreatedEvent struct {
	ID         int64   `json:"id"`
	UserID     int64   `json:"user_id"`
	TotalPrice float64 `json:"total_price"`
	Status     string  `json:"status"`
	Currency   string  `json:"currency"`
}

// StartOrderCreatedConsumer starts a Kafka consumer that listens for
// order.created events and automatically creates payment records.
// The idempotent CreatePayment ensures duplicate messages are handled safely.
func StartOrderCreatedConsumer(
	ctx context.Context,
	brokers []string,
	topic string,
	consumerGroup string,
	uc *UseCase,
	logger zerolog.Logger,
) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  consumerGroup,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer reader.Close()

	logger.Info().Str("topic", topic).Str("group", consumerGroup).Msg("kafka consumer started")

	for {
		select {
		case <-ctx.Done():
			logger.Info().Msg("kafka consumer stopping")
			return nil
		default:
		}

		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			logger.Error().Err(err).Msg("kafka consumer - ReadMessage failed")
			continue
		}

		var event OrderCreatedEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			logger.Error().Err(err).Str("raw", string(msg.Value)).Msg("kafka consumer - failed to unmarshal order event")
			continue
		}

		currency := event.Currency
		if currency == "" {
			currency = "usd"
		}

		_, err = uc.CreatePayment(ctx, entity.CreatePaymentInput{
			OrderID:  event.ID,
			UserID:   event.UserID,
			Amount:   event.TotalPrice,
			Currency: currency,
		})
		if err != nil {
			logger.Error().Err(err).Int64("order_id", event.ID).Msg("kafka consumer - failed to create payment")
			continue
		}

		logger.Info().
			Int64("order_id", event.ID).
			Float64("amount", event.TotalPrice).
			Msg("kafka consumer - payment created for order")
	}
}
