FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app
COPY go.mod go.sum ./
COPY pkg/ pkg/
COPY proto/ proto/
COPY services/gateway/ services/gateway/

WORKDIR /app/services/gateway
ENV GOWORK=off
RUN go build -o /bin/gateway ./cmd/app

FROM alpine:3.19

WORKDIR /
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /bin/gateway /bin/gateway
COPY services/gateway/config/config.yaml /config/config.yaml

EXPOSE 8080

ENTRYPOINT ["/bin/gateway"]
