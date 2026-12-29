package garage

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/privatefiles"
)

const (
	cleanupInterval = time.Hour
	// The cleanup is later than the end of the restore window, so they never meet.
	cleanupDelay = time.Hour
	// A file without a record is younger than this only while it is being uploaded.
	orphanAge = 24 * time.Hour
)

// Cleaner removes items for good when they can no longer be restored.
type Cleaner struct {
	pool  *pgxpool.Pool
	store privatefiles.Store
}

func NewCleaner(pool *pgxpool.Pool, privateDir string) *Cleaner {
	return &Cleaner{pool: pool, store: FileStore(privateDir)}
}

// Run cleans at once and then every hour until the context ends.
func (cleaner *Cleaner) Run(ctx context.Context, logger *slog.Logger) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		if err := cleaner.Clean(ctx, time.Now()); err != nil && ctx.Err() == nil {
			logger.Error("garage cleanup failed", slog.String("error", err.Error()))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Clean removes files before their records: after a failure the record is
// still there and the next run tries again.
func (cleaner *Cleaner) Clean(ctx context.Context, now time.Time) error {
	cutoff := now.Add(-restoreWindow - cleanupDelay)
	if err := withTx(ctx, cleaner.pool, "garage cleanup", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT f.storage_key
			FROM garage_files f
			JOIN garage_vehicles v ON v.id = f.vehicle_id
			LEFT JOIN garage_maintenance_entries e ON e.id = f.entry_id
			LEFT JOIN garage_fuel_entries u ON u.id = f.fuel_entry_id
			LEFT JOIN garage_documents d ON d.id = f.document_id
			WHERE f.deleted_at < $1 OR v.deleted_at < $1 OR e.deleted_at < $1 OR u.deleted_at < $1 OR d.deleted_at < $1
		`, cutoff)
		if err != nil {
			return fmt.Errorf("list expired files: %w", err)
		}
		keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("scan expired files: %w", err)
		}
		if err := cleaner.store.Remove(keys...); err != nil {
			return fmt.Errorf("remove expired files: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM garage_files WHERE storage_key = ANY($1)`, keys); err != nil {
			return fmt.Errorf("delete expired file records: %w", err)
		}
		for _, item := range slices.Backward(deletables) {
			if _, err := tx.Exec(ctx, `DELETE FROM `+item.table+` WHERE deleted_at < $1`, cutoff); err != nil {
				return fmt.Errorf("delete expired garage %s: %w", item.kind, err)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	return cleaner.removeOrphans(ctx, now)
}

// removeOrphans covers an interrupted upload and rows deleted by the database
// itself, for example together with a user.
func (cleaner *Cleaner) removeOrphans(ctx context.Context, now time.Time) error {
	keys, err := cleaner.store.KeysBefore(now.Add(-orphanAge))
	if err != nil || len(keys) == 0 {
		return err
	}
	rows, err := cleaner.pool.Query(ctx, `
		SELECT key FROM unnest($1::text[]) AS key
		WHERE NOT EXISTS (SELECT 1 FROM garage_files WHERE storage_key = key)
	`, keys)
	if err != nil {
		return fmt.Errorf("find files without records: %w", err)
	}
	orphans, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("scan files without records: %w", err)
	}
	return cleaner.store.Remove(orphans...)
}
