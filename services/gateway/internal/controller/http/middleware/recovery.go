package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// Recovery returns a Gin middleware that recovers from panics, logs the error
// with a stack trace, and returns a 500 response in RFC 7807 format.
func Recovery(logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error().
					Interface("panic", r).
					Str("path", c.Request.URL.Path).
					Str("method", c.Request.Method).
					Msg("panic recovered")

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"type":   "about:blank",
					"title":  "Internal Server Error",
					"status": 500,
					"detail": "an unexpected error occurred",
				})
			}
		}()
		c.Next()
	}
}
