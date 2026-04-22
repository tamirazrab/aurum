// Package circuitbreaker provides a thin wrapper around sony/gobreaker
// for protecting inter-service gRPC calls. When a downstream service
// becomes unresponsive, the breaker trips open and fails fast -- reducing
// resource exhaustion and cascading failures.
package circuitbreaker

import (
	"fmt"
	"time"

	"github.com/sony/gobreaker"
)

// Config holds tuning parameters exposed via Viper config.
type Config struct {
	MaxRequests  uint32        // half-open: requests allowed to probe health
	Interval     time.Duration // closed: rolling window for counting failures
	Timeout      time.Duration // open: time before switching to half-open
	FailureRatio float64       // trip when failures/total exceeds this ratio (0-1)
	MinRequests  uint32        // minimum requests in the window before evaluating
}

// DefaultConfig returns sane defaults for a low-latency gRPC call.
func DefaultConfig() Config {
	return Config{
		MaxRequests:  3,
		Interval:     30 * time.Second,
		Timeout:      10 * time.Second,
		FailureRatio: 0.6,
		MinRequests:  5,
	}
}

// New creates a gobreaker CircuitBreaker with the given service name.
func New(name string, cfg Config) *gobreaker.CircuitBreaker {
	return gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        name,
		MaxRequests: cfg.MaxRequests,
		Interval:    cfg.Interval,
		Timeout:     cfg.Timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests < cfg.MinRequests {
				return false
			}
			ratio := float64(counts.TotalFailures) / float64(counts.Requests)
			return ratio >= cfg.FailureRatio
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			fmt.Printf("circuit breaker %s: %s -> %s\n", name, from, to)
		},
	})
}
