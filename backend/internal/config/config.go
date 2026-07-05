package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Env  string `envconfig:"APP_ENV" default:"development"`
	Port string `envconfig:"APP_PORT" default:"8080"`

	DBHost     string `envconfig:"DB_HOST" default:"localhost"`
	DBPort     string `envconfig:"DB_PORT" default:"5432"`
	DBUser     string `envconfig:"DB_USER" default:"postgres"`
	DBPassword string `envconfig:"DB_PASSWORD" default:"postgres"`
	DBName     string `envconfig:"DB_NAME" default:"investinsight"`
	DBSSLMode  string `envconfig:"DB_SSLMODE" default:"disable"`

	JWTAccessSecret  string `envconfig:"JWT_ACCESS_SECRET" default:"dev-access-secret"`
	JWTRefreshSecret string `envconfig:"JWT_REFRESH_SECRET" default:"dev-refresh-secret"`

	PriceProvider        string        `envconfig:"PRICE_PROVIDER" default:"static"`
	PriceHistoryInterval time.Duration `envconfig:"PRICE_HISTORY_INTERVAL" default:"1h"`

	InsightProvider        string        `envconfig:"INSIGHT_PROVIDER" default:"static"`
	InsightRefreshInterval time.Duration `envconfig:"INSIGHT_REFRESH_INTERVAL" default:"6h"`
	GeminiAPIKey           string        `envconfig:"GEMINI_API_KEY" default:""`
	GeminiModel            string        `envconfig:"GEMINI_MODEL" default:"gemini-2.0-flash"`
}

func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
