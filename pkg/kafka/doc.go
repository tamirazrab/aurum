// Package kafka provides a Kafka producer, consumer, and a transactional
// outbox relay that polls the outbox_events table and publishes to Kafka
// using SELECT ... FOR UPDATE SKIP LOCKED for exactly-once delivery.
package kafka
