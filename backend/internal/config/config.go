package config

import (
	"fmt"
	"os"
)

type Config struct {
	Address     string
	DatabaseURL string
}

func Load() (Config, error) {
	cfg := Config{Address: os.Getenv("API_ADDRESS"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if cfg.Address == "" {
		cfg.Address = ":8080"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}
