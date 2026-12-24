// Command rebuild-search fills the search columns of all cards and offers. Run it after loading
// data with plain SQL or after a change of the text normalization. It is safe to run at any time.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/searchindex"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to the YAML configuration file")
	flag.Parse()
	if err := rebuild(context.Background(), *configPath); err != nil {
		slog.Error("rebuild search failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func rebuild(ctx context.Context, configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()
	points, offers, err := searchindex.Rebuild(ctx, pool)
	if err != nil {
		return err
	}
	slog.Info("search data rebuilt", slog.Int("cards", points), slog.Int("offers", offers))
	return nil
}
