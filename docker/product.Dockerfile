FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app
COPY go.mod go.sum ./
COPY pkg/ pkg/
COPY proto/ proto/
COPY services/product/ services/product/

WORKDIR /app/services/product
ENV GOWORK=off
RUN go build -o /bin/product-service ./cmd/app

FROM alpine:3.19

WORKDIR /
RUN apk add --no-cache ca-certificates tzdata
COPY --from=migrate/migrate:v4.18.2 /migrate /usr/local/bin/migrate
COPY services/product/migrations /migrations
COPY docker/entrypoint-with-migrate.sh /entrypoint-with-migrate.sh
RUN chmod +x /entrypoint-with-migrate.sh
COPY --from=builder /bin/product-service /bin/product-service
COPY services/product/config/config.yaml /config/config.yaml

EXPOSE 50052

ENV MIGRATE_TABLE=schema_migrations_product
ENTRYPOINT ["/entrypoint-with-migrate.sh"]
CMD ["/bin/product-service"]
