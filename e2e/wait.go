package e2e

import (
	"context"
	"fmt"
	"time"
)

// waitUntil polls cond until it returns true or ctx is done. Uses exponential
// backoff starting at initial, capped at maxStep, between attempts.
func waitUntil(ctx context.Context, initial, maxStep time.Duration, cond func() bool) error {
	if initial <= 0 {
		initial = 100 * time.Millisecond
	}
	if maxStep <= 0 {
		maxStep = 2 * time.Second
	}
	next := initial
	for {
		if cond() {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waitUntil: %w", ctx.Err())
		case <-time.After(next):
		}
		next *= 2
		if next > maxStep {
			next = maxStep
		}
	}
}
