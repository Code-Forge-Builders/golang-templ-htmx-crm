package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	_ "github.com/joho/godotenv/autoload"
)

type Config struct {
	// App Config
	Port string `env:"PORT" default:"8080"`

	// JWT Config
	JwtSecret    string `env:"JWT_SECRET" default:"secret"`
	JwtExpiresIn int    `env:"JWT_EXPIRES_IN" default:"3600" validate:"required,min=3600"`

	// Database Config
	DBHost           string `env:"DB_HOST" envRequired:"true"`
	DBPort           string `env:"DB_PORT" envDefault:"5432"`
	DBUser           string `env:"DB_USER" envRequired:"true"`
	DBPassword       string `env:"DB_PASSWORD" envRequired:"true"`
	DBName           string `env:"DB_NAME" envRequired:"true"`
	DBSSLMode        string `env:"DB_SSL_MODE" envDefault:"disable"`
	DBConnMaxRetries int    `env:"DB_CONN_MAX_RETRIES"`
	DBRetryDelay     int    `env:"DB_RETRY_DELAY"`
}

func Load() (*Config, error) {
	var config Config
	if err := env.Parse(&config); err != nil {
		return nil, fmt.Errorf("failed to load environment variables: %w", err)
	}
	return &config, nil
}

func (c *Config) GetDatabaseDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}
