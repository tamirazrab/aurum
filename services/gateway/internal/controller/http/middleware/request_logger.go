package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// RequestLogger creates a Gin middleware that logs every HTTP request with
// method, path, status, latency, and optional trace_id from OpenTelemetry.
func RequestLogger(logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		latency := time.Since(start)
		event := logger.Info().
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Int("status", c.Writer.Status()).
			Dur("latency", latency).
			Str("ip", c.ClientIP())

		if traceID, exists := c.Get("trace_id"); exists {
			event = event.Str("trace_id", traceID.(string))
		}

		event.Msg("request")
	}
}
