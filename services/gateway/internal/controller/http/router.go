package http

import (
	"time"

	"github.com/ducnpdev/godev-kit/services/gateway/internal/controller/http/middleware"
	v1 "github.com/ducnpdev/godev-kit/services/gateway/internal/controller/http/v1"
	pkgotel "github.com/ducnpdev/godev-kit/pkg/otel"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog"
)

// RouterConfig holds the configuration for setting up the HTTP router.
type RouterConfig struct {
	JWTSecret          string
	RedisClient        *redis.Client
	RequestsPerSecond  int
	BurstSize          int
	RateLimiterEnabled bool
	AllowedOrigins     []string
	Timeout            time.Duration
	Logger             zerolog.Logger
}

// NewRouter creates the Gin router with all middleware and v1 route group.
func NewRouter(cfg RouterConfig, v1Controller *v1.Controller) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Global middleware
	router.Use(middleware.Recovery(cfg.Logger))
	router.Use(middleware.RequestLogger(cfg.Logger))
	router.Use(pkgotel.GinTraceMiddleware())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	router.Use(middleware.RateLimiter(cfg.RedisClient, cfg.RequestsPerSecond, cfg.BurstSize, cfg.RateLimiterEnabled, cfg.Logger))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Public routes (no auth required)
	public := router.Group("/api/v1")
	{
		public.POST("/auth/register", v1Controller.Register)
		public.POST("/auth/login", v1Controller.Login)
		public.POST("/auth/refresh", v1Controller.RefreshToken)
		public.POST("/webhooks/stripe", v1Controller.StripeWebhook)
	}

	// Protected routes (JWT required)
	protected := router.Group("/api/v1")
	protected.Use(middleware.JWTAuth(cfg.JWTSecret))
	{
		protected.GET("/users/me", v1Controller.GetCurrentUser)

		protected.POST("/products", v1Controller.CreateProduct)
		protected.GET("/products/:id", v1Controller.GetProduct)
		protected.GET("/products", v1Controller.ListProducts)
		protected.PUT("/products/:id", v1Controller.UpdateProduct)
		protected.DELETE("/products/:id", v1Controller.DeleteProduct)

		protected.POST("/orders", v1Controller.CreateOrder)
		protected.GET("/orders/:id", v1Controller.GetOrder)
		protected.GET("/orders", v1Controller.ListOrders)

		protected.GET("/payments/order/:order_id", v1Controller.GetPayment)
		protected.POST("/payments/checkout", v1Controller.InitiateCheckout)
	}

	return router
}
