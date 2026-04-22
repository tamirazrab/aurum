package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog"
)

// Token bucket Lua script: attempts to consume one token from the bucket.
// Returns 1 if allowed, 0 if rate limited.
const rateLimiterLuaScript = `
local key = KEYS[1]
local max_tokens = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local bucket = redis.call("HMGET", key, "tokens", "last_refill")
local tokens = tonumber(bucket[1])
local last_refill = tonumber(bucket[2])

if tokens == nil then
    tokens = max_tokens
    last_refill = now
end

local elapsed = now - last_refill
local new_tokens = math.min(max_tokens, tokens + elapsed * refill_rate)

if new_tokens >= 1 then
    new_tokens = new_tokens - 1
    redis.call("HMSET", key, "tokens", new_tokens, "last_refill", now)
    redis.call("EXPIRE", key, math.ceil(max_tokens / refill_rate) + 1)
    return 1
else
    redis.call("HMSET", key, "tokens", new_tokens, "last_refill", now)
    redis.call("EXPIRE", key, math.ceil(max_tokens / refill_rate) + 1)
    return 0
end
`

// RateLimiter creates a Gin middleware that enforces per-IP rate limiting
// using a Redis-backed token bucket algorithm. On Redis failure, it fails
// open (allows the request) and logs a warning.
func RateLimiter(client *redis.Client, requestsPerSecond, burstSize int, enabled bool, logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !enabled {
			c.Next()
			return
		}

		key := "rate_limit:" + c.ClientIP()
		now := float64(time.Now().UnixMilli()) / 1000.0

		result, err := client.Eval(c.Request.Context(), rateLimiterLuaScript,
			[]string{key},
			burstSize,
			requestsPerSecond,
			now,
		).Int()

		if err != nil {
			// Fail open: allow the request but warn
			logger.Warn().Err(err).Str("ip", c.ClientIP()).Msg("rate limiter - Redis eval failed, allowing request")
			c.Next()
			return
		}

		if result == 0 {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"type":   "about:blank",
				"title":  "Too Many Requests",
				"status": 429,
				"detail": "rate limit exceeded, please try again later",
			})
			return
		}

		c.Next()
	}
}
