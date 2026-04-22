//go:build e2e

// Package e2e holds integration tests against a running stack.
//
// Prerequisite:
//  1. docker compose -f docker/docker-compose.yaml up -d
//  2. make migrate-up
//
// Run:
//
//	E2E_GATEWAY_URL=http://127.0.0.1:8080 make e2e-test
//
// Optional env:
//   - E2E_HTTP_TIMEOUT (default 30s) — per HTTP request
//   - E2E_READY_TIMEOUT (default 2m) — wait for GET /health
//   - E2E_POLL_INITIAL / E2E_POLL_MAX_STEP / E2E_POLL_DEADLINE — async polling (order→payment)
//   - E2E_JWT_SECRET — must match gateway; used to mint an expired token for auth edge tests
//   - E2E_BAD_GATEWAY_URL — for connection-failure test (default http://127.0.0.1:59999)
//   - E2E_STRIPE_SECRET_KEY — if set, runs checkout initiation test (payment-service must use a valid Stripe test key)
package e2e

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// testEnv holds configuration parsed once in TestMain.
var testEnv struct {
	GatewayURL       string
	HTTPTimeout      time.Duration
	ReadyTimeout     time.Duration
	PollInitial      time.Duration
	PollMaxStep      time.Duration
	PollDeadline     time.Duration
	JWTSecret        string
	BadGatewayURL    string
	StripeSecretKey  string
	sharedHTTPClient *http.Client
}

func TestMain(m *testing.M) {
	parseTestEnv()

	testEnv.sharedHTTPClient = &http.Client{Timeout: testEnv.HTTPTimeout}

	ctx, cancel := context.WithTimeout(context.Background(), testEnv.ReadyTimeout)
	defer cancel()

	gw := &GatewayClient{BaseURL: testEnv.GatewayURL, HTTP: testEnv.sharedHTTPClient}
	if err := waitForHealthy(ctx, gw); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "e2e: gateway not healthy at %q: %v\n"+
			"Start stack: docker compose -f docker/docker-compose.yaml up -d && make migrate-up\n", testEnv.GatewayURL, err)
		os.Exit(1)
	}

	os.Exit(m.Run())
}

func parseTestEnv() {
	testEnv.GatewayURL = getenvDefault("E2E_GATEWAY_URL", "http://127.0.0.1:8080")
	testEnv.HTTPTimeout = getenvDuration("E2E_HTTP_TIMEOUT", 30*time.Second)
	testEnv.ReadyTimeout = getenvDuration("E2E_READY_TIMEOUT", 2*time.Minute)
	testEnv.PollInitial = getenvDuration("E2E_POLL_INITIAL", 300*time.Millisecond)
	testEnv.PollMaxStep = getenvDuration("E2E_POLL_MAX_STEP", 3*time.Second)
	testEnv.PollDeadline = getenvDuration("E2E_POLL_DEADLINE", 45*time.Second)
	testEnv.JWTSecret = os.Getenv("E2E_JWT_SECRET")
	testEnv.BadGatewayURL = getenvDefault("E2E_BAD_GATEWAY_URL", "http://127.0.0.1:59999")
	testEnv.StripeSecretKey = os.Getenv("E2E_STRIPE_SECRET_KEY")
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvDuration(key string, def time.Duration) time.Duration {
	s := os.Getenv(key)
	if s == "" {
		return def
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return d
}

func waitForHealthy(ctx context.Context, gw *GatewayClient) error {
	return waitUntil(ctx, testEnv.PollInitial, testEnv.PollMaxStep, func() bool {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, gw.url("/health"), nil)
		if err != nil {
			return false
		}
		resp, err := gw.HTTP.Do(req)
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
}

func newGatewayClient(t *testing.T) *GatewayClient {
	t.Helper()
	return &GatewayClient{BaseURL: testEnv.GatewayURL, HTTP: testEnv.sharedHTTPClient}
}

// pollContext returns a context bounded by E2E_POLL_DEADLINE for async assertions.
func pollContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testEnv.PollDeadline)
	t.Cleanup(cancel)
	return ctx
}

// waitForPaymentPending polls until payment exists for the order or deadline.
func waitForPaymentPending(t *testing.T, gw *GatewayClient, accessToken string, orderID int64) *paymentResponse {
	t.Helper()
	ctx := pollContext(t)
	var last *paymentResponse
	var lastCode int
	err := waitUntil(ctx, testEnv.PollInitial, testEnv.PollMaxStep, func() bool {
		p, code, err := gw.GetPaymentByOrder(ctx, accessToken, orderID)
		lastCode = code
		if err != nil {
			return false
		}
		if code != http.StatusOK {
			return false
		}
		last = p
		return p != nil && p.Status == "pending"
	})
	require.NoError(t, err, "payment for order %d not reachable with status pending (last HTTP %d)", orderID, lastCode)
	require.NotNil(t, last)
	return last
}

func uniqueEmail(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("e2e-%d-%s@example.com", time.Now().UnixNano(), sanitizeName(t.Name()))
}

func sanitizeName(name string) string {
	b := make([]rune, 0, len(name))
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b = append(b, r)
		} else {
			b = append(b, '-')
		}
	}
	return string(b)
}
