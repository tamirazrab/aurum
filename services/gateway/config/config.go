package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App         App         `mapstructure:"APP"`
	HTTP        HTTP        `mapstructure:"HTTP"`
	JWT         JWT         `mapstructure:"JWT"`
	Redis       Redis       `mapstructure:"REDIS"`
	RateLimiter RateLimiter `mapstructure:"RATE_LIMITER"`
	CORS        CORS        `mapstructure:"CORS"`
	Services    Services    `mapstructure:"SERVICES"`
	Log         Log         `mapstructure:"LOG"`
}

type App struct {
	Name    string `mapstructure:"NAME"`
	Version string `mapstructure:"VERSION"`
}

type HTTP struct {
	Port    string        `mapstructure:"PORT"`
	Timeout time.Duration `mapstructure:"TIMEOUT"`
}

type JWT struct {
	Secret string `mapstructure:"SECRET"`
}

type Redis struct {
	URL string `mapstructure:"URL"`
}

type RateLimiter struct {
	RequestsPerSecond int  `mapstructure:"REQUESTS_PER_SECOND"`
	BurstSize         int  `mapstructure:"BURST_SIZE"`
	Enabled           bool `mapstructure:"ENABLED"`
}

type CORS struct {
	AllowedOrigins []string `mapstructure:"ALLOWED_ORIGINS"`
}

type Services struct {
	UserGRPC    string `mapstructure:"USER_GRPC"`
	ProductGRPC string `mapstructure:"PRODUCT_GRPC"`
	OrderGRPC   string `mapstructure:"ORDER_GRPC"`
	PaymentGRPC string `mapstructure:"PAYMENT_GRPC"`
}

type Log struct {
	Level string `mapstructure:"LEVEL"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}
	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AddConfigPath("config")
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AutomaticEnv()
	_ = v.BindEnv("redis.url", "REDIS_URL")
	_ = v.BindEnv("http.port", "HTTP_PORT")
	_ = v.BindEnv("jwt.secret", "JWT_SECRET")
	_ = v.BindEnv("services.user_grpc", "SERVICES_USER_GRPC")
	_ = v.BindEnv("services.product_grpc", "SERVICES_PRODUCT_GRPC")
	_ = v.BindEnv("services.order_grpc", "SERVICES_ORDER_GRPC")
	_ = v.BindEnv("services.payment_grpc", "SERVICES_PAYMENT_GRPC")
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("config unmarshal error: %w", err)
	}
	applyGatewayEnvOverrides(cfg)
	return cfg, nil
}

func applyGatewayEnvOverrides(cfg *Config) {
	if s := os.Getenv("REDIS_URL"); s != "" {
		cfg.Redis.URL = s
	}
	if s := os.Getenv("HTTP_PORT"); s != "" {
		cfg.HTTP.Port = s
	}
	if s := os.Getenv("JWT_SECRET"); s != "" {
		cfg.JWT.Secret = s
	}
	if s := os.Getenv("SERVICES_USER_GRPC"); s != "" {
		cfg.Services.UserGRPC = s
	}
	if s := os.Getenv("SERVICES_PRODUCT_GRPC"); s != "" {
		cfg.Services.ProductGRPC = s
	}
	if s := os.Getenv("SERVICES_ORDER_GRPC"); s != "" {
		cfg.Services.OrderGRPC = s
	}
	if s := os.Getenv("SERVICES_PAYMENT_GRPC"); s != "" {
		cfg.Services.PaymentGRPC = s
	}
}
