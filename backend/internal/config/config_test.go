package config

import (
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("APP_ENV", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("CT_LOG_BASE_URL", "")
	t.Setenv("CT_POLL_INTERVAL", "")
	t.Setenv("CT_BATCH_SIZE", "")
	t.Setenv("CT_HTTP_TIMEOUT", "")
	t.Setenv("FRONTEND_ORIGIN", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.CTPollInterval != 60*time.Second {
		t.Errorf("poll interval default = %v", cfg.CTPollInterval)
	}
	if cfg.CTBatchSize != 100 {
		t.Errorf("batch size default = %d", cfg.CTBatchSize)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("http addr default = %q", cfg.HTTPAddr)
	}
	if got := len(cfg.FrontendOrigin); got != 2 {
		t.Errorf("frontend origin count = %d", got)
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing DATABASE_URL")
	}
}

func TestLoad_InvalidBatchSize(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost/db")
	t.Setenv("CT_BATCH_SIZE", "0")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for zero batch size")
	}
}
