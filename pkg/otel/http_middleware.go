package otel

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace"
)

// GinTraceMiddleware extracts the OpenTelemetry trace_id and span_id from the
// current request context and injects them into the Gin context so downstream
// handlers and loggers can include them in structured log output.
func GinTraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		span := trace.SpanFromContext(c.Request.Context())
		if span.SpanContext().IsValid() {
			c.Set("trace_id", span.SpanContext().TraceID().String())
			c.Set("span_id", span.SpanContext().SpanID().String())
		}

		c.Next()
	}
}

// ZerologTraceHook is a zerolog hook that adds trace_id and span_id fields
// to every log entry when an active OpenTelemetry span is present in context.
type ZerologTraceHook struct{}

// Run implements zerolog.Hook. It's a no-op here because trace context is
// injected per-request via GinTraceMiddleware. Use LoggerWithTraceContext
// instead for per-request loggers.
func (h ZerologTraceHook) Run(e *zerolog.Event, level zerolog.Level, msg string) {
	// Trace context is injected per-request; this hook is a placeholder
	// for global logger integration.
}

// LoggerWithTraceContext creates a sub-logger enriched with trace_id and span_id
// from the given Gin context. Use this at the start of each handler.
func LoggerWithTraceContext(c *gin.Context, logger zerolog.Logger) zerolog.Logger {
	traceID, exists := c.Get("trace_id")
	if !exists {
		return logger
	}

	spanID, _ := c.Get("span_id")

	return logger.With().
		Str("trace_id", traceID.(string)).
		Str("span_id", spanID.(string)).
		Logger()
}
