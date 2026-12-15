package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL      string
	Port             string
	CORSAllowOrigins string
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:      strings.TrimSpace(os.Getenv("DATABASE_URL")),
		Port:             strings.TrimSpace(os.Getenv("PORT")),
		CORSAllowOrigins: strings.TrimSpace(os.Getenv("CORS_ALLOW_ORIGINS")),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL environment variable is required")
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	if cfg.CORSAllowOrigins == "" {
		cfg.CORSAllowOrigins = "*"
	}

	return cfg, nil
}
