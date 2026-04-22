package otel

import (
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

// GRPCServerUnaryInterceptor returns a gRPC unary server interceptor that
// records OpenTelemetry spans for each incoming RPC call.
func GRPCServerUnaryInterceptor() grpc.UnaryServerInterceptor {
	return otelgrpc.UnaryServerInterceptor() //nolint:staticcheck // otelgrpc API
}

// GRPCServerStreamInterceptor returns a gRPC stream server interceptor that
// records OpenTelemetry spans for each incoming stream.
func GRPCServerStreamInterceptor() grpc.StreamServerInterceptor {
	return otelgrpc.StreamServerInterceptor() //nolint:staticcheck // otelgrpc API
}

// GRPCClientUnaryInterceptor returns a gRPC unary client interceptor that
// propagates trace context on outgoing RPC calls.
func GRPCClientUnaryInterceptor() grpc.UnaryClientInterceptor {
	return otelgrpc.UnaryClientInterceptor() //nolint:staticcheck // otelgrpc API
}

// GRPCClientStreamInterceptor returns a gRPC stream client interceptor that
// propagates trace context on outgoing streams.
func GRPCClientStreamInterceptor() grpc.StreamClientInterceptor {
	return otelgrpc.StreamClientInterceptor() //nolint:staticcheck // otelgrpc API
}

// NewGRPCServerWithOTel creates a new gRPC server pre-configured with
// OpenTelemetry unary and stream interceptors.
func NewGRPCServerWithOTel(extraOpts ...grpc.ServerOption) *grpc.Server {
	opts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(GRPCServerUnaryInterceptor()),
		grpc.ChainStreamInterceptor(GRPCServerStreamInterceptor()),
	}
	opts = append(opts, extraOpts...)

	return grpc.NewServer(opts...)
}

// GRPCDialOptionsWithOTel returns gRPC dial options that include
// OpenTelemetry client interceptors for trace context propagation.
func GRPCDialOptionsWithOTel() []grpc.DialOption {
	return []grpc.DialOption{
		grpc.WithChainUnaryInterceptor(GRPCClientUnaryInterceptor()),
		grpc.WithChainStreamInterceptor(GRPCClientStreamInterceptor()),
	}
}
