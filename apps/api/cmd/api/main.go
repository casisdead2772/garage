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
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/garage"
	"pasat/apps/api/internal/httpserver"
	"pasat/apps/api/internal/logging"
	"pasat/apps/api/internal/messaging"
	"pasat/apps/api/internal/notifications"
)

// shutdownTimeout bounds graceful shutdown: in-flight requests get this
// much time to complete after a termination signal.
const shutdownTimeout = 10 * time.Second

// notificationConns: five workers rarely query at the same moment, and one
// connection holds the Telegram lock.
const notificationConns = 5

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

	stopNotifications, err := startNotifications(cfg, logger)
	if err != nil {
		return err
	}
	defer stopNotifications()

	cleanupCtx, stopCleanup := context.WithCancel(context.Background())
	defer stopCleanup()
	go garage.NewCleaner(pool, cfg.PrivateDir).Run(cleanupCtx, logger)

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
	stopNotifications()
	logger.Info("http server stopped")
	return nil
}

// startNotifications runs the worker inside the API process: it needs no other
// container, and any number of replicas may run it because events are claimed in
// the database. Its own small pool keeps it from taking connections of requests.
// The returned function stops it and waits for the messages in progress.
func startNotifications(cfg *config.Config, logger *slog.Logger) (func(), error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("create notification pool: %w", err)
	}
	poolConfig.MaxConns = notificationConns
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create notification pool: %w", err)
	}
	dispatcher := notifications.NewDispatcher(pool, notifications.Options{
		SMS:       messaging.NewSMS(cfg.Environment, httpserver.SMSConfig(cfg), logger),
		Telegram:  messaging.NewTelegram(cfg.TelegramURL, cfg.TelegramBotToken),
		PublicURL: cfg.PublicURL, Location: cfg.Location,
	}, logger)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		dispatcher.Run(ctx)
	}()
	return sync.OnceFunc(func() {
		cancel()
		select {
		case <-done:
			pool.Close()
		case <-time.After(shutdownTimeout):
			// The events in progress are returned to the queue by any replica later.
			logger.Warn("notification worker did not stop in time")
		}
	}), nil
}

// readyTimeout bounds the optional startup ping; it intentionally reuses the
// same bound as the readiness probe to keep behaviour consistent.
func readyTimeout() time.Duration { return 2 * time.Second }
