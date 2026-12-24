// Command bootstrap-admin explicitly grants client and admin roles to a phone account.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/config"
)

var phonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

func main() {
	phone := flag.String("phone", "", "account phone in international E.164 format")
	configPath := flag.String("config", "config.yaml", "path to the YAML configuration file")
	flag.Parse()
	if !phonePattern.MatchString(*phone) {
		slog.Error("phone must use international E.164 format")
		os.Exit(2)
	}
	if err := grant(*phone, *configPath); err != nil {
		slog.Error("bootstrap admin failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	slog.Info("client and admin roles granted")
}

func grant(phone, configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin bootstrap: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (phone) VALUES ($1)
		ON CONFLICT (phone) DO UPDATE SET updated_at = now()
		RETURNING id::text
	`, phone).Scan(&userID); err != nil {
		return fmt.Errorf("upsert user: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role)
		VALUES ($1::uuid, 'client'), ($1::uuid, 'admin')
		ON CONFLICT DO NOTHING
	`, userID); err != nil {
		return fmt.Errorf("grant roles: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit bootstrap: %w", err)
	}
	return nil
}
