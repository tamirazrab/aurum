package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App   App   `mapstructure:"APP"`
	GRPC  GRPC  `mapstructure:"GRPC"`
	PG    PG    `mapstructure:"PG"`
	Redis Redis `mapstructure:"REDIS"`
	Log   Log   `mapstructure:"LOG"`
	OTel  OTel  `mapstructure:"OTEL"`
}

type App struct {
	Name    string `mapstructure:"NAME"`
	Version string `mapstructure:"VERSION"`
}

type GRPC struct {
	Port string `mapstructure:"PORT"`
}

type PG struct {
	URL             string        `mapstructure:"URL"`
	PoolMax         int           `mapstructure:"POOL_MAX"`
	MaxConnLifetime time.Duration `mapstructure:"MAX_CONN_LIFETIME"`
}

type Redis struct {
	URL string `mapstructure:"URL"`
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
	_ = v.BindEnv("redis.url", "REDIS_URL")
	_ = v.BindEnv("grpc.port", "GRPC_PORT")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("config unmarshal error: %w", err)
	}
	applyProductEnvOverrides(cfg)
	return cfg, nil
}

func applyProductEnvOverrides(cfg *Config) {
	if s := os.Getenv("PG_URL"); s != "" {
		cfg.PG.URL = s
	}
	if s := os.Getenv("REDIS_URL"); s != "" {
		cfg.Redis.URL = s
	}
	if s := os.Getenv("GRPC_PORT"); s != "" {
		cfg.GRPC.Port = s
	}
}
