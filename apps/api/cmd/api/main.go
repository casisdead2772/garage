// Command api runs the Garage HTTP API.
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

	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/httpserver"
	"pasat/apps/api/internal/logging"
)

// shutdownTimeout bounds graceful shutdown: in-flight requests get this
// much time to complete after a termination signal.
const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("process terminated with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config.yaml", "path to the YAML configuration file")
	flag.Parse()
	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := logging.New()

	// The pool is created lazily; the process stays up and reports readiness
	// via /health/ready when the database is temporarily unreachable.
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(context.Background(), readyTimeout())
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		logger.Warn("database is not reachable at startup; readiness will report it",
			slog.String("error", err.Error()))
	}

	e := httpserver.New(cfg, logger, pool)
	address := httpserver.Address(cfg)

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting http server", slog.String("address", address))
		if err := e.Start(address); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Info("shutdown signal received", slog.String("signal", sig.String()))
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	}

	ctx, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelShutdown()
	if err := e.Shutdown(ctx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	if err := <-errCh; err != nil {
		return fmt.Errorf("http server: %w", err)
	}
	logger.Info("http server stopped")
	return nil
}

// readyTimeout bounds the optional startup ping; it intentionally reuses the
// same bound as the readiness probe to keep behaviour consistent.
func readyTimeout() time.Duration { return 2 * time.Second }
