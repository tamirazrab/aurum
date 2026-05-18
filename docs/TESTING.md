# Testing this codebase

This repo is a **Go workspace** (`go.work`): a **root module** (`internal/`, `pkg/`, `config/`, `cmd/`) plus **five service modules** under `services/` (gateway, user, product, order, payment) and an **`e2e`** module. Tests are split by speed and dependencies: start with **fast unit tests**, then **full `make test`**, then **E2E** when you need confidence against a real stack.

---

## Where to start (recommended order)

| Step | What | When |
|------|------|------|
| 1 | One package you care about | Learning a feature or debugging |
| 2 | `make test` | Before every commit / PR |
| 3 | `make check` | Full gate: lint + tests + build |
| 4 | `make e2e-test` | After Docker stack + migrations |

---

## Prerequisites

- **Go** (version in root `go.mod`).
- **golangci-lint** — for `make lint` / `make check` (install: [golangci-lint](https://golangci-lint.run/welcome/install/) or `go install` the version you use elsewhere).
- **E2E only:** Docker with Compose, services able to bind expected ports, **[golang-migrate](https://github.com/golang-migrate/migrate)** CLI for `make migrate-up`.

From the **repository root** (`aurum/`), run all commands below unless noted.

---

## Step 1 — Run tests in a single package (fastest feedback)

Use this while you change one area.

**Root module (shared library / monolith-style code):**

```bash
go test -race -count=1 ./internal/usecase/translation/...
go test -race -count=1 ./internal/controller/http/v1/...
```

**One microservice:**

```bash
cd services/payment && go test -race -count=1 ./...
cd services/gateway && go test -race -count=1 ./internal/controller/http/...
```

**Flags:**

- `-race` — data race detector (also used in `make test`).
- `-count=1` — disable test cache (useful when debugging flaky tests).
- `-v` — verbose test names.

---

## Step 2 — Run all unit tests (`make test`)

Runs **everything** that does not need Docker:

1. **`test-root`** — `go test` on `./internal/...`, `./pkg/...`, `./config/...`, `./cmd/...`.
2. **`test-services`** — each of `gateway`, `user`, `product`, `order`, `payment`.

```bash
make test
```

This **does not** run:

- **`e2e`** (separate module; needs `-tags e2e` and a live gateway).
- **`examples/kafka_control_test.go`** — tagged `//go:build integration`; run only with `-tags=integration` if you have the demo stack up.

---

## Step 3 — Lint and full local gate (`make check`)

```bash
make check
```

This runs:

1. **`make lint`** — `golangci-lint` on **each service** under `services/*` (not the full root module; see below).
2. **`make test`** — as in Step 2.
3. **`make build`** — builds all service binaries into `bin/`.

Optional **root shared code** lint (may still report legacy issues):

```bash
make lint-root
```

---

## Step 4 — Coverage (optional)

```bash
make coverage
```

Produces `coverage-root.out` at the repo root and `coverage.out` inside each service directory while the command runs. Use `go tool cover -html=coverage-root.out` if you want a browser report for the root module.

---

## Step 5 — End-to-end tests (HTTP against the real API)

E2E lives in **`e2e/`** and uses **`//go:build e2e`**. It talks to the **gateway** over HTTP (not to gRPC directly).

**5.1 Start dependencies**

```bash
docker compose -f docker/docker-compose.yaml up -d
```

**5.2 Run database migrations**

```bash
make migrate-up
```

Adjust `PG_URL` if your Postgres URL differs (see `Makefile`).

**5.3 Point tests at the gateway and run**

Default in tests is `http://127.0.0.1:8080`. If your gateway listens elsewhere:

```bash
export E2E_GATEWAY_URL=http://127.0.0.1:8080
make e2e-test
```

See `e2e/main_test.go` for optional variables (`E2E_JWT_SECRET`, Stripe, timeouts, etc.).

**5.4 Optional: Stripe checkout slice of E2E**

If you set `E2E_STRIPE_SECRET_KEY`, some tests exercise checkout; the payment service must use a compatible **Stripe test** key.

---

## How tests are organized (mental model)

- **Usecase tests** (`services/*/internal/usecase/...`) — business rules, mocks for DB/gRPC; good place to test **authorization (e.g. IDOR)** and **idempotency**.
- **HTTP (gateway)** (`services/gateway/internal/controller/http/...`) — Gin router with **stub gRPC clients** and `httptest`.
- **Root HTTP** (`internal/controller/http/v1/...`) — monolith-template routes with mocked use cases (separate from the microservice gateway).
- **Config tests** — env overrides (e.g. `services/gateway/config/config_env_test.go`).
- **E2E** — full flows: auth, products, orders, payments, error and security paths.

CI (if enabled) typically runs **`go work sync`**, **`make lint`**, **`make test`**, **`make build`** — same idea as `make check` minus anything you only run locally.

---

## Quick command cheat sheet

| Goal | Command |
|------|---------|
| All unit tests | `make test` |
| Lint + test + build | `make check` |
| E2E only | `make e2e-test` (after stack + `migrate-up`) |
| List Make targets | `make help` |

For short **resume / interview** phrasing, see [aurum-cv-testing-bullets.md](./aurum-cv-testing-bullets.md).
