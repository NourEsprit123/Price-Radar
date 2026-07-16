package config

import "os"

// Config holds runtime configuration read from environment variables.
type Config struct {
	DatabaseURL string
	Port        string
}

// Load reads config from the environment, falling back to sane local defaults.
func Load() Config {
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
	}
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = "postgres://postgres:postgres@localhost:5432/priceradar?sslmode=disable"
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	return cfg
}
