package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the user service.
type Config struct {
	App  App  `mapstructure:"APP"`
	GRPC GRPC `mapstructure:"GRPC"`
	PG   PG   `mapstructure:"PG"`
	Log  Log  `mapstructure:"LOG"`
	JWT  JWT  `mapstructure:"JWT"`
	OTel OTel `mapstructure:"OTEL"`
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

type Log struct {
	Level string `mapstructure:"LEVEL"`
}

type JWT struct {
	Secret     string        `mapstructure:"SECRET"`
	AccessTTL  time.Duration `mapstructure:"ACCESS_TTL"`
	RefreshTTL time.Duration `mapstructure:"REFRESH_TTL"`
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
	_ = v.BindEnv("grpc.port", "GRPC_PORT")
	_ = v.BindEnv("jwt.secret", "JWT_SECRET")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("config unmarshal error: %w", err)
	}
	applyUserEnvOverrides(cfg)
	return cfg, nil
}

func applyUserEnvOverrides(cfg *Config) {
	if s := os.Getenv("PG_URL"); s != "" {
		cfg.PG.URL = s
	}
	if s := os.Getenv("GRPC_PORT"); s != "" {
		cfg.GRPC.Port = s
	}
	if s := os.Getenv("JWT_SECRET"); s != "" {
		cfg.JWT.Secret = s
	}
}
