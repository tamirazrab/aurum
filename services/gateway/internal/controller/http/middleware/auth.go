package middleware

import (
	"net/http"
	"strings"

	"github.com/ducnpdev/godev-kit/pkg/auth"
	"github.com/gin-gonic/gin"
)

// JWTAuth creates a Gin middleware that validates JWT tokens from the
// Authorization header. On success, it sets "user_id" and "user_role"
// in the Gin context for downstream handlers. Uses safe claim parsing
// with type assertions — never panics on malformed tokens.
func JWTAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"type":   "about:blank",
				"title":  "Unauthorized",
				"status": 401,
				"detail": "missing Authorization header",
			})
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"type":   "about:blank",
				"title":  "Unauthorized",
				"status": 401,
				"detail": "invalid Authorization header format, expected: Bearer <token>",
			})
			return
		}

		claims, err := auth.ParseAndValidateToken(jwtSecret, parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"type":   "about:blank",
				"title":  "Unauthorized",
				"status": 401,
				"detail": "invalid or expired token",
			})
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

// GetUserIDFromContext extracts the authenticated user_id from Gin context.
// Returns 0 if not set (should not happen after JWTAuth middleware).
func GetUserIDFromContext(c *gin.Context) int64 {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0
	}

	id, ok := userID.(int64)
	if !ok {
		return 0
	}
	return id
}
