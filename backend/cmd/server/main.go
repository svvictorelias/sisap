// Command server runs the Brand Protection Monitor backend: CT poller +
// REST API. Configuration comes from env vars (see internal/config).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sisap/bpm-backend/internal/config"
	"github.com/sisap/bpm-backend/internal/ct"
	"github.com/sisap/bpm-backend/internal/httpapi"
	"github.com/sisap/bpm-backend/internal/monitor"
	"github.com/sisap/bpm-backend/internal/storage"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "run a healthcheck against HTTP_ADDR and exit")
	flag.Parse()

	if *healthcheck {
		os.Exit(runHealthcheck())
	}

	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)
	logger.Info("starting",
		"app_env", cfg.AppEnv,
		"http_addr", cfg.HTTPAddr,
		"poll_interval", cfg.CTPollInterval.String(),
		"batch_size", cfg.CTBatchSize)

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(rootCtx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("pgxpool new: %w", err)
	}
	defer pool.Close()

	// Retry database ping briefly so we can start before Postgres is ready.
	if err := waitForDB(rootCtx, pool, logger, 30*time.Second); err != nil {
		return fmt.Errorf("db not ready: %w", err)
	}

	repo := storage.NewRepo(pool)
	client := ct.NewClient(cfg.CTLogBaseURL, cfg.CTHTTPTimeout)
	poller := monitor.New(monitor.Config{
		PollInterval:   cfg.CTPollInterval,
		BatchSize:      cfg.CTBatchSize,
		RequestTimeout: cfg.CTHTTPTimeout * 4,
	}, client, repo, logger)

	// Poller goroutine.
	pollerDone := make(chan struct{})
	go func() {
		defer close(pollerDone)
		poller.Run(rootCtx)
	}()

	// HTTP server.
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewServer(repo, poller, logger, cfg.FrontendOrigin).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	httpErr := make(chan error, 1)
	go func() {
		logger.Info("http listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			httpErr <- err
		}
		close(httpErr)
	}()

	select {
	case <-rootCtx.Done():
		logger.Info("shutdown signal received")
	case err, ok := <-httpErr:
		if ok && err != nil {
			logger.Error("http server error", "err", err)
			stop()
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Warn("http shutdown", "err", err)
	}
	<-pollerDone
	logger.Info("bye")
	return nil
}

func waitForDB(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger, max time.Duration) error {
	deadline := time.Now().Add(max)
	attempt := 0
	for {
		attempt++
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return err
		}
		logger.Warn("db not ready, retrying", "attempt", attempt, "err", err)
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func runHealthcheck() int {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	if addr[0] == ':' {
		addr = "localhost" + addr
	}
	c := &http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get("http://" + addr + "/healthz")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
