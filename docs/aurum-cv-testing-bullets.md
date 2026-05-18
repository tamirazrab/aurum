# Aurum — CV / interview snippets (testing & architecture)

Use these as short bullets on a resume or in spoken answers. Adjust numbers if the repo changes (run `find . -name '*_test.go' | wc -l` for test file count).

## One-line architecture (how pieces connect)

**HTTP clients → API gateway (Gin, JWT, Redis rate limiting, CORS) → gRPC to four services (user, product, order, payment); protobuf contracts in `proto/`; Postgres and Redis per service; optional E2E against Docker Compose via the `e2e` module (`-tags e2e`).**

## Suggested resume bullets

1. **Architecture:** Designed and implemented a Go `go.work` monorepo: an HTTP API gateway (JWT auth, Redis-backed rate limiting) fronts four gRPC microservices (user, product, order, payment) with shared Protocol Buffer APIs, transactional outbox to Kafka for orders, and Stripe-backed payments.

2. **Testing:** Built a layered test suite—table-driven use case unit tests with mocked dependencies and `-race` in `make test`; `httptest` on HTTP routers (monolith and gateway) with gRPC client stubs; E2E package (`//go:build e2e`) against a live stack for auth, catalog, order/payment flows, and security cases (e.g. IDOR, JWT edge cases). GitHub Actions CI runs `go work sync`, `make lint`, `make test`, and `make build`.

3. **Quality / process:** `make test` runs the shared root module (`internal/`, `pkg/`, `config/`, `cmd/`) and every service module; `make check` runs lint + test + build; E2E and `-tags=integration` examples are documented as separate, environment-dependent runs.

## Quick metrics (approximate; verify locally)

| Metric | Value |
|--------|--------|
| `*_test.go` files in repo (approx.) | 17+ |
| Default unit test entrypoint | `make test` |
| E2E | `make e2e-test` (requires Compose + migrations) |
| Examples live Kafka demo | `go test -tags=integration ./examples/...` |

## Commands interviewers may ask for

- Full local gate: `make check` (E2E not included; run `make e2e-test` with stack up).
- E2E: `docker compose -f docker/docker-compose.yaml up -d`, `make migrate-up`, then `E2E_GATEWAY_URL=http://127.0.0.1:8080 make e2e-test`.
