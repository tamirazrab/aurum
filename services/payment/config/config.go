package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App    App    `mapstructure:"APP"`
	GRPC   GRPC   `mapstructure:"GRPC"`
	HTTP   HTTP   `mapstructure:"HTTP"`
	PG     PG     `mapstructure:"PG"`
	Kafka  Kafka  `mapstructure:"KAFKA"`
	Stripe Stripe `mapstructure:"STRIPE"`
	Order  Order  `mapstructure:"ORDER"`
	Log    Log    `mapstructure:"LOG"`
	OTel   OTel   `mapstructure:"OTEL"`
}

type App struct {
	Name    string `mapstructure:"NAME"`
	Version string `mapstructure:"VERSION"`
}

type GRPC struct {
	Port string `mapstructure:"PORT"`
}

type HTTP struct {
	Port string `mapstructure:"PORT"`
}

type PG struct {
	URL             string        `mapstructure:"URL"`
	PoolMax         int           `mapstructure:"POOL_MAX"`
	MaxConnLifetime time.Duration `mapstructure:"MAX_CONN_LIFETIME"`
}

type Kafka struct {
	Brokers       []string `mapstructure:"BROKERS"`
	ConsumerGroup string   `mapstructure:"CONSUMER_GROUP"`
	OrderTopic    string   `mapstructure:"ORDER_TOPIC"`
}

type Stripe struct {
	SecretKey     string `mapstructure:"SECRET_KEY"`
	WebhookSecret string `mapstructure:"WEBHOOK_SECRET"`
}

type Order struct {
	GRPCAddress string `mapstructure:"GRPC_ADDRESS"`
}

type Log struct {
	Level string `mapstructure:"LEVEL"`
}

type OTel struct {
	Enabled      bool   `mapstructure:"ENABLED"`
	CollectorURL string `mapstructure:"COLLECTOR_URL"`
	Environment  string `mapstructure:"ENVIRONMENT"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}
	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AddConfigPath("config")
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AutomaticEnv()
	_ = v.BindEnv("pg.url", "PG_URL")
	_ = v.BindEnv("kafka.brokers", "KAFKA_BROKERS")
	_ = v.BindEnv("order.grpc_address", "ORDER_GRPC_ADDRESS")
	_ = v.BindEnv("stripe.secret_key", "STRIPE_SECRET_KEY")
	_ = v.BindEnv("stripe.webhook_secret", "STRIPE_WEBHOOK_SECRET")
	_ = v.BindEnv("grpc.port", "GRPC_PORT")
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("config unmarshal error: %w", err)
	}
	applyPaymentEnvOverrides(cfg)
	return cfg, nil
}

func applyPaymentEnvOverrides(cfg *Config) {
	if s := os.Getenv("PG_URL"); s != "" {
		cfg.PG.URL = s
	}
	if s := os.Getenv("KAFKA_BROKERS"); s != "" {
		parts := strings.Split(s, ",")
		var brokers []string
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				brokers = append(brokers, p)
			}
		}
		if len(brokers) > 0 {
			cfg.Kafka.Brokers = brokers
		}
	}
	if s := os.Getenv("ORDER_GRPC_ADDRESS"); s != "" {
		cfg.Order.GRPCAddress = s
	}
	if s := os.Getenv("STRIPE_SECRET_KEY"); s != "" {
		cfg.Stripe.SecretKey = s
	}
	if s := os.Getenv("STRIPE_WEBHOOK_SECRET"); s != "" {
		cfg.Stripe.WebhookSecret = s
	}
	if s := os.Getenv("GRPC_PORT"); s != "" {
		cfg.GRPC.Port = s
	}
}
