# Cloud-Native Distributed Transaction System

A production-grade microservices system built with **Go, gRPC, Kafka, PostgreSQL, Redis, Stripe, and Kubernetes** -- designed to demonstrate clean architecture, distributed systems patterns, and cloud-native best practices.

## Architecture

```mermaid
flowchart TB
    Client[Client / Postman] -->|HTTP REST| Gateway

    subgraph Gateway [API Gateway :8080]
        Router[Gin HTTP Router]
        MW[JWT Auth + Rate Limiter + CORS + OTel]
    end

    subgraph Services
        User[User Service :50051<br/>gRPC + Health Check]
        Product[Product Service :50052<br/>gRPC + Redis Cache]
        Order[Order Service :50053<br/>gRPC + Outbox + CQRS]
        Payment[Payment Service :50054<br/>gRPC + Stripe + Kafka Consumer]
    end

    Gateway -->|gRPC + Circuit Breaker| User
    Gateway -->|gRPC + Circuit Breaker| Product
    Gateway -->|gRPC + Circuit Breaker| Order
    Gateway -->|gRPC + Circuit Breaker| Payment

    Order -->|Transactional Outbox| Kafka[(Kafka)]
    Kafka -->|order.created| Payment
    Payment -->|gRPC: UpdateOrderStatus| Order
    Order -->|gRPC: Stock Check| Product

    User --> PG[(PostgreSQL)]
    Product --> PG
    Order --> PG
    Payment --> PG
    Product --> Redis[(Redis)]

    subgraph Observability
        OTel[OTel Collector]
        Jaeger[Jaeger UI]
    end

    Services -->|OTLP traces| OTel
    OTel --> Jaeger
```

## Key Patterns Demonstrated

| Pattern | Implementation |
|---------|---------------|
| **Clean Architecture** | Entity -> UseCase -> Repository -> Controller layers with interface contracts |
| **Transactional Outbox** | Order + outbox event in single DB transaction; relay goroutine publishes to Kafka |
| **CQRS (Light)** | Separate `OrderCommandHandler` / `OrderQueryHandler` interfaces |
| **Circuit Breaker** | `sony/gobreaker` on all inter-service gRPC calls (fail-fast on downstream failures) |
| **Domain Events** | Typed event structs (`OrderCreatedEvent`, `PaymentCompletedEvent`) via outbox |
| **Idempotent Consumers** | `UNIQUE(order_id)` constraint prevents duplicate payment creation |
| **IDOR Prevention** | All order/payment queries validate `user_id` ownership |
| **Cache-Aside** | Product reads check Redis first; writes invalidate cache |
| **Token Bucket Rate Limiting** | Redis Lua script with fail-open on Redis errors |
| **Stripe Integration** | Checkout Sessions + webhook signature verification + session ID persistence |
| **OpenTelemetry** | Distributed tracing across gRPC services with Jaeger UI |
| **gRPC Health Checks** | `grpc.health.v1` on all backend services for Kubernetes readiness probes |
| **Graceful Shutdown** | SIGTERM handling with health status transition + resource cleanup |
| **Dependency Injection** | Explicit constructor injection -- no globals, no `init()` abuse |
| **Transaction Manager** | Usecase layer uses `TxManager` interface -- no pgx/pool leak into business logic |

## Project Structure

```
go-distributed/
├── proto/                     # Protobuf definitions + generated Go code
│   ├── v1/                    # .proto files (single source of truth)
│   ├── gen/go/                # Generated Go types and gRPC interfaces
│   ├── buf.yaml               # Buf configuration
│   └── buf.gen.yaml           # Buf code generation config
├── pkg/                       # Shared Go packages
│   ├── auth/                  # JWT signing/parsing + bcrypt
│   ├── circuitbreaker/        # sony/gobreaker wrapper for gRPC resilience
│   ├── errutil/               # Domain errors -> gRPC status mapping
│   ├── otel/                  # OpenTelemetry tracer + interceptors
│   ├── postgres/              # pgxpool + Squirrel query builder wrapper
│   ├── redis/                 # go-redis client wrapper
│   ├── kafka/                 # Producer, consumer, outbox relay
│   └── logger/                # zerolog structured logging
├── services/
│   ├── gateway/               # HTTP API Gateway (Gin)
│   │   └── internal/
│   │       ├── app/           # Composition root
│   │       └── controller/    # HTTP handlers + middleware
│   ├── user/                  # User auth (Register, Login, JWT)
│   │   └── internal/
│   │       ├── entity/        # Domain model + errors
│   │       ├── usecase/       # Business logic
│   │       └── repo/          # Postgres repository
│   ├── product/               # Product CRUD + Redis cache
│   │   └── internal/
│   │       ├── entity/        # Domain model + errors
│   │       ├── usecase/       # Business logic with cache-aside
│   │       └── repo/          # Postgres + Redis adapters
│   ├── order/                 # Order management + transactional outbox
│   │   └── internal/
│   │       ├── entity/        # Domain model + events + errors
│   │       ├── usecase/       # CQRS command/query handlers
│   │       └── repo/          # Postgres + outbox + gRPC client + tx manager
│   └── payment/               # Stripe payments + Kafka consumer
│       └── internal/
│           ├── entity/        # Domain model + events + errors
│           ├── usecase/       # Business logic + Kafka consumer
│           └── repo/          # Postgres + Stripe gateway + gRPC client
├── docker/                    # Docker Compose + multi-stage Dockerfiles
├── k8s/                       # Kubernetes manifests with Kustomize
├── .github/workflows/         # CI pipeline (lint, test, build, security)
├── .golangci.yml              # Linter configuration
├── Makefile                   # Build automation
└── go.work                    # Go workspace for multi-module development
```

## Quick Start

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- (Optional) `buf` CLI for proto generation
- (Optional) `kubectl` for Kubernetes deployment
- (Optional) [`golang-migrate` CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) (`migrate`) if you run `make migrate-up` against a local Postgres

### Run Locally

```bash
# Start infrastructure (Postgres, Redis, Kafka, Jaeger)
make docker-up

# If you run service binaries on the host (make run-user, etc.), apply DB schema first:
make migrate-up
# Default PG_URL is localhost; override if needed:
# make migrate-up PG_URL='postgres://user:pass@host:5432/microservice_db?sslmode=disable'

# Build all services
make build

# Run tests with race detector
make test

# Run a specific service locally
make run-gateway
make run-user
make run-order
```

### Run with Docker

```bash
make docker-build
make docker-up
```

Each app image runs **`golang-migrate` in its entrypoint** ([`docker/entrypoint-with-migrate.sh`](docker/entrypoint-with-migrate.sh)) before starting the process, using that service’s `services/<name>/migrations` and the same `x-migrations-table=schema_migrations_*` names as `make migrate-up`. No separate Compose job is required.

### Database migrations (local / manual)

| Scenario | What to run |
|----------|-------------|
| `make docker-up` (full stack) | Migrations run automatically in each service container entrypoint. |
| `make run-*` on the host with Docker only for Postgres/Redis/Kafka | `make migrate-up` once (or after schema changes). |

`make migrate-down` rolls back **one** step per service track (payment → order → product → user). Default `PG_URL` is `postgres://postgres:password@localhost:5432/microservice_db?sslmode=disable` (must include a `?…` query so Makefile can append `&x-migrations-table=…`).

### Troubleshooting

- **`dial tcp 127.0.0.1:5432` / `[::1]:5432` from inside an app container:** The process is still using host-style Postgres URLs. Compose sets `PG_URL` to `postgres:5432`. Rebuild app images after pulling config fixes: `docker compose -f docker/docker-compose.yaml build --no-cache user-service product-service order-service payment-service gateway`. Check: `docker compose -f docker/docker-compose.yaml exec user-service env | grep PG_URL` (expect host `postgres`, not `localhost`).
- **`relation "outbox_events" does not exist`:** Schema not applied. Rebuild app images and check container logs for migrate errors; on the host run `make migrate-up`.

### API Examples

```bash
# Register a user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"full_name":"John Doe","email":"john@example.com","password":"securePassword123"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"securePassword123"}'

# Create a product (with JWT token)
curl -X POST http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Widget","description":"A fine widget","price":29.99,"stock":100}'

# Create an order
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"items":[{"product_id":1,"quantity":2}]}'

# Initiate payment (redirects to Stripe Checkout)
curl -X POST http://localhost:8080/api/v1/payments/checkout \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"order_id":1,"customer_email":"john@example.com","success_url":"http://localhost:3000/success","cancel_url":"http://localhost:3000/cancel"}'
```

## Architecture Decision Records

### Why Clean Architecture?

Each microservice follows **Hexagonal Architecture** (Ports and Adapters). The domain and usecase layers have zero knowledge of infrastructure. This makes the codebase:
- **Testable**: usecases are tested with mock doubles, no database required
- **Swappable**: swap Postgres for MySQL, or Stripe for another gateway, without touching business logic
- **Readable**: a new developer can understand the business rules without wading through HTTP/gRPC plumbing

### Why Transactional Outbox?

Publishing Kafka events after a database commit creates a window where the commit succeeds but the publish fails (data loss). The **transactional outbox** writes the event inside the same SQL transaction as the order. A separate relay goroutine polls the outbox with `SELECT ... FOR UPDATE SKIP LOCKED` and publishes to Kafka, guaranteeing **exactly-once semantics** between the database and the message broker.

### Why CQRS (Light)?

The order service separates `OrderCommandHandler` (CreateOrder, UpdateOrderStatus) from `OrderQueryHandler` (GetOrderByID, ListOrdersByUser). This is a **light CQRS**: same database, separate interfaces. It communicates intent clearly and allows independent scaling of read/write paths in the future.

### Why Circuit Breakers?

Inter-service gRPC calls use `sony/gobreaker`. When a downstream service becomes unresponsive, the breaker trips open and fails fast -- reducing resource exhaustion and cascading failures. Configuration (threshold, timeout, half-open probing) is tunable per client.

## Key Flows

### Order Creation Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant GW as Gateway
    participant O as Order Service
    participant P as Product Service
    participant K as Kafka
    participant Pay as Payment Service

    C->>GW: POST /api/v1/orders
    GW->>O: gRPC CreateOrder
    O->>P: gRPC GetProduct (stock check)
    P-->>O: Product details + stock
    O->>O: BEGIN TX
    O->>O: INSERT order + items
    O->>O: INSERT outbox_event
    O->>O: COMMIT TX
    O-->>GW: Order response
    GW-->>C: 201 Created
    Note over O,K: Outbox relay (async)
    O->>K: Publish order.created
    K->>Pay: Consume order.created
    Pay->>Pay: Create payment record
```

### Payment Checkout Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant GW as Gateway
    participant Pay as Payment Service
    participant S as Stripe
    participant O as Order Service

    C->>GW: POST /api/v1/payments/checkout
    GW->>Pay: gRPC InitiateCheckout
    Pay->>S: Create Checkout Session
    S-->>Pay: session_id + checkout_url
    Pay->>Pay: UPDATE stripe_session_id
    Pay-->>GW: CheckoutSession
    GW-->>C: checkout_url
    C->>S: Redirect to Stripe
    S->>GW: Webhook: checkout.session.completed
    GW->>Pay: gRPC HandleWebhook
    Pay->>Pay: GetByStripeSessionID
    Pay->>Pay: MarkAsPaid
    Pay->>O: gRPC UpdateOrderStatus(paid)
```

## Technology Stack

| Category | Technology |
|----------|-----------|
| Language | Go 1.24 |
| HTTP Framework | Gin |
| RPC | gRPC with Protocol Buffers (buf) |
| Database | PostgreSQL 16 (pgx + Squirrel) |
| Cache | Redis 7 (go-redis) |
| Message Broker | Apache Kafka (segmentio/kafka-go) |
| Payment Gateway | Stripe (Checkout Sessions) |
| Resilience | Circuit breaker (sony/gobreaker) |
| Observability | OpenTelemetry + Jaeger |
| Containerization | Docker multi-stage builds |
| Orchestration | Kubernetes with Kustomize |
| CI/CD | GitHub Actions |
| Testing | Go testing + mock doubles |
| Linting | golangci-lint + buf lint |

## Weaknesses Addressed

This project systematically fixes all weaknesses identified in the original codebase:

1. **Transaction Handling** -- Replaced panic-based `CommitOrRollback` with idiomatic `defer tx.Rollback()` + explicit `tx.Commit()` via `TxManager` interface
2. **Distributed Consistency** -- Implemented transactional outbox pattern instead of publishing after commit
3. **Security** -- Unified JWT v4 with safe claim parsing, IDOR prevention, configurable CORS, Stripe webhook signature verification
4. **Observability** -- Full OpenTelemetry tracing across all services with Jaeger
5. **Testing** -- Unit tests with mock doubles for all services
6. **CI/CD** -- GitHub Actions with golangci-lint, govulncheck, buf lint
7. **Proto Consolidation** -- Single `proto/` directory with buf for code generation
8. **Configuration** -- All addresses configurable via Viper YAML + env vars
9. **Resilience** -- Circuit breakers on all inter-service gRPC calls
10. **Clean Architecture** -- No infrastructure leaks into usecase layer (TxManager abstraction, interface-only dependencies)

## License

MIT
