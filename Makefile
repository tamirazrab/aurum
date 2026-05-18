.PHONY: proto lint lint-root lint-services test test-root test-services e2e-test build docker-build docker-up docker-down k8s-apply help \
       run-gateway run-user run-product run-order run-payment \
       coverage coverage-root coverage-services migrate-up migrate-down check mocks tidy

SERVICES := gateway user product order payment

## --- Development ---

## run-gateway: Start the API gateway locally
run-gateway:
	cd services/gateway && go run ./cmd/app

## run-user: Start the user service locally
run-user:
	cd services/user && go run ./cmd/app

## run-product: Start the product service locally
run-product:
	cd services/product && go run ./cmd/app

## run-order: Start the order service locally
run-order:
	cd services/order && go run ./cmd/app

## run-payment: Start the payment service locally
run-payment:
	cd services/payment && go run ./cmd/app

## --- Quality ---

## proto: Generate protobuf Go code using buf
proto:
	cd proto && buf generate

## lint: Run golangci-lint on all service modules (same as before; root shared code: see lint-root)
lint: lint-services

## lint-root: golangci on root module packages (excludes examples/); optional — may report existing issues
lint-root:
	@echo "==> Linting root module (internal, pkg, config, cmd)"
	golangci-lint run --config .golangci.yml ./internal/... ./pkg/... ./config/... ./cmd/...

## lint-services: golangci on each service sub-module
lint-services:
	@for svc in $(SERVICES); do \
		echo "==> Linting $$svc"; \
		( cd "services/$$svc" && golangci-lint run --config ../../.golangci.yml ./... ) || exit 1; \
	done

## test: Run unit tests on root module then all services (e2e and integration-tagged tests excluded)
test: test-root test-services

## test-root: internal/, pkg/, and other root-module packages (not examples integration tests)
test-root:
	@echo "==> Testing root module (./internal/... ./pkg/... ./config/... ./cmd/...)"
	go test -v -race -count=1 ./internal/... ./pkg/... ./config/... ./cmd/...

## test-services: all microservice modules (workspace members under services/*)
test-services:
	@for svc in $(SERVICES); do \
		echo "==> Testing $$svc"; \
		( cd "services/$$svc" && go test -v -race -count=1 ./... ) || exit 1; \
	done

## e2e-test: Run HTTP integration tests against a running stack (docker compose + migrate-up)
e2e-test:
	cd e2e && go test -tags=e2e -v -count=1 -timeout 5m ./...

## coverage: Run tests with coverage report (root module + all services; excludes e2e / -tags=integration)
coverage: coverage-root coverage-services

## coverage-root: coverage for shared packages
coverage-root:
	@echo "==> Coverage root module"
	go test -coverprofile=coverage-root.out ./internal/... ./pkg/... ./config/... ./cmd/... && go tool cover -func=coverage-root.out

## coverage-services: per-service coverage (same as before)
coverage-services:
	@for svc in $(SERVICES); do \
		echo "==> Coverage $$svc"; \
		( cd "services/$$svc" && go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out ) || exit 1; \
	done

## build: Build all service binaries
build:
	@for svc in $(SERVICES); do \
		echo "==> Building $$svc"; \
		( cd "services/$$svc" && go build -o "../../bin/$$svc" ./cmd/app ) || exit 1; \
	done

## check: Run lint + test + build in one shot (excludes e2e; run `make e2e-test` separately)
check: lint test build
	@echo "All checks passed."

## mocks: Generate mock files from contracts
mocks:
	@for svc in $(SERVICES); do \
		echo "==> Generating mocks for $$svc"; \
		( cd "services/$$svc" && go generate ./... ) || exit 1; \
	done

## tidy: Run go mod tidy on all modules
tidy:
	go work sync
	@for svc in $(SERVICES); do \
		echo "==> Tidying $$svc"; \
		( cd "services/$$svc" && go mod tidy ) || exit 1; \
	done

## --- Infrastructure ---

## docker-build: Build all Docker images
docker-build:
	@for svc in $(SERVICES); do \
		echo "==> Docker build $$svc"; \
		docker build -t godev-kit/$$svc:latest -f docker/$$svc.Dockerfile .; \
	done

## docker-up: Start all services with docker compose
docker-up:
	docker compose -f docker/docker-compose.yaml up -d

## docker-down: Stop all services
docker-down:
	docker compose -f docker/docker-compose.yaml down

## k8s-apply: Apply Kubernetes manifests
k8s-apply:
	kubectl apply -k k8s/

## --- Database ---

# Shared Postgres URL (must include a query string, e.g. ?sslmode=disable, so we can append &x-migrations-table=…).
PG_URL ?= postgres://postgres:password@localhost:5432/microservice_db?sslmode=disable

## migrate-up: Run database migrations for all services (requires golang-migrate CLI: https://github.com/golang-migrate/migrate)
migrate-up:
	@echo "==> Migrating user (up)"
	migrate -path services/user/migrations -database "$(PG_URL)&x-migrations-table=schema_migrations_user" up
	@echo "==> Migrating product (up)"
	migrate -path services/product/migrations -database "$(PG_URL)&x-migrations-table=schema_migrations_product" up
	@echo "==> Migrating order (up)"
	migrate -path services/order/migrations -database "$(PG_URL)&x-migrations-table=schema_migrations_order" up
	@echo "==> Migrating payment (up)"
	migrate -path services/payment/migrations -database "$(PG_URL)&x-migrations-table=schema_migrations_payment" up

## migrate-down: Roll back one step per service migration track (reverse dependency-friendly order)
migrate-down:
	@echo "==> Migrating payment (down 1)"
	migrate -path services/payment/migrations -database "$(PG_URL)&x-migrations-table=schema_migrations_payment" down 1
	@echo "==> Migrating order (down 1)"
	migrate -path services/order/migrations -database "$(PG_URL)&x-migrations-table=schema_migrations_order" down 1
	@echo "==> Migrating product (down 1)"
	migrate -path services/product/migrations -database "$(PG_URL)&x-migrations-table=schema_migrations_product" down 1
	@echo "==> Migrating user (down 1)"
	migrate -path services/user/migrations -database "$(PG_URL)&x-migrations-table=schema_migrations_user" down 1

## help: Show this help
help:
	@echo "Available targets:"
	@grep -E '^## ' Makefile | sed 's/## /  /'
