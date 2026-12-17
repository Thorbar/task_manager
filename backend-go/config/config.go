package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser, DBPassword, DBHost, DBPort, DBName string
	Port, JWTSecret, FrontendURL               string
	AllowedOrigins                             []string
}

func Load() (*Config, error) {
	// External environment variables take precedence; .env is optional in Docker.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load environment: %w", err)
	}
	cfg := &Config{
		DBUser: env("DB_USER", "taskmanager"), DBPassword: os.Getenv("DB_PASSWORD"),
		DBHost: env("DB_HOST", "127.0.0.1"), DBPort: env("DB_PORT", "3306"),
		DBName: env("DB_NAME", "task_manager"), Port: ":" + env("PORT", "8080"),
		JWTSecret: os.Getenv("JWT_SECRET"), FrontendURL: env("FRONTEND_URL", "http://localhost:5173"),
		AllowedOrigins: strings.Split(env("ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:4173"), ","),
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET must contain at least 32 characters")
	}
	if cfg.DBPassword == "" {
		return nil, errors.New("DB_PASSWORD is required")
	}
	for i := range cfg.AllowedOrigins {
		cfg.AllowedOrigins[i] = strings.TrimSpace(cfg.AllowedOrigins[i])
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
