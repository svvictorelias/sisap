// Package config loads runtime configuration from environment variables.
//
// Defaults are suitable for local development. Load returns an error if a
// required value is missing or malformed so the process fails fast at startup.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the runtime configuration for the backend service.
type Config struct {
	AppEnv         string
	LogLevel       slog.Level
	HTTPAddr       string
	DatabaseURL    string
	CTLogBaseURL   string
	CTPollInterval time.Duration
	CTBatchSize    int
	CTHTTPTimeout  time.Duration
	FrontendOrigin []string
}

// Load reads configuration from the process environment and returns a
// validated Config. Missing required values cause a non-nil error.
func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:         getEnv("APP_ENV", "development"),
		LogLevel:       parseLogLevel(getEnv("LOG_LEVEL", "info")),
		HTTPAddr:       getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL:    getEnv("DATABASE_URL", ""),
		CTLogBaseURL:   getEnv("CT_LOG_BASE_URL", "https://ct.cloudflare.com/logs/nimbus2026/"),
		FrontendOrigin: parseCSV(getEnv("FRONTEND_ORIGIN", "http://localhost:5173,http://localhost:8081")),
	}

	interval, err := time.ParseDuration(getEnv("CT_POLL_INTERVAL", "60s"))
	if err != nil {
		return nil, fmt.Errorf("config: invalid CT_POLL_INTERVAL: %w", err)
	}
	cfg.CTPollInterval = interval

	timeout, err := time.ParseDuration(getEnv("CT_HTTP_TIMEOUT", "15s"))
	if err != nil {
		return nil, fmt.Errorf("config: invalid CT_HTTP_TIMEOUT: %w", err)
	}
	cfg.CTHTTPTimeout = timeout

	batchSize, err := strconv.Atoi(getEnv("CT_BATCH_SIZE", "100"))
	if err != nil || batchSize <= 0 {
		return nil, fmt.Errorf("config: invalid CT_BATCH_SIZE: must be a positive integer")
	}
	cfg.CTBatchSize = batchSize

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("config: DATABASE_URL is required")
	}
	if !strings.HasSuffix(cfg.CTLogBaseURL, "/") {
		cfg.CTLogBaseURL += "/"
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func parseCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
