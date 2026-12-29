package dictionary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/textmatch"
)

const (
	loadTimeout = 5 * time.Second
	// Other API replicas see an edited alias after at most this time.
	snapshotTTL = time.Minute
)

// Dictionary keeps the whole reference list in memory: it is small, rarely changes and is needed by every search.
type Dictionary struct {
	pool     *pgxpool.Pool
	mu       sync.Mutex
	snapshot *Snapshot
	loadedAt time.Time
}

func New(pool *pgxpool.Pool) *Dictionary {
	return &Dictionary{pool: pool}
}

// Snapshot returns the active tags and areas. If the database fails, the previous snapshot stays in use.
func (d *Dictionary) Snapshot(ctx context.Context) (*Snapshot, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.snapshot != nil && time.Since(d.loadedAt) < snapshotTTL {
		return d.snapshot, nil
	}
	// The result is shared, so it must not depend on one client staying connected.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
	defer cancel()
	snapshot, err := d.load(ctx)
	if err != nil {
		if d.snapshot != nil {
			return d.snapshot, nil
		}
		return nil, err
	}
	d.snapshot, d.loadedAt = snapshot, time.Now()
	return snapshot, nil
}

func (d *Dictionary) invalidate() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.loadedAt = time.Time{}
}

func (d *Dictionary) load(ctx context.Context) (*Snapshot, error) {
	tags, err := d.listTags(ctx)
	if err != nil {
		return nil, err
	}
	snapshot := &Snapshot{}
	for _, tag := range tags {
		if tag.Kind == KindWork {
			snapshot.Works = append(snapshot.Works, tag)
		} else {
			snapshot.Makes = append(snapshot.Makes, tag)
		}
	}
	rows, err := d.pool.Query(ctx, `
		SELECT slug, name, name_ru, aliases, ST_Y(center::geometry), ST_X(center::geometry), radius_meters
		FROM search_areas ORDER BY slug
	`)
	if err != nil {
		return nil, fmt.Errorf("list search areas: %w", err)
	}
	snapshot.Areas, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Area, error) {
		var area Area
		err := row.Scan(&area.Slug, &area.Name, &area.NameRU, &area.Aliases, &area.Latitude, &area.Longitude, &area.RadiusMeters)
		return &area, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan search areas: %w", err)
	}
	return snapshot, nil
}

// TODO: Restore moderation filtering after the skeleton stage; all tag links are currently counted.
func (d *Dictionary) listTags(ctx context.Context) ([]*Tag, error) {
	rows, err := d.pool.Query(ctx, `
		WITH offered AS (
			SELECT pt.tag_id, pt.auto_service_point_id AS point_id FROM auto_service_point_tags pt
			UNION
			SELECT o.work_tag_id, o.auto_service_point_id FROM services o WHERE o.is_active AND o.work_tag_id IS NOT NULL
			UNION
			SELECT t.id, s.id FROM tags t JOIN auto_service_points s ON s.category = t.service_category
		), counts AS (
			SELECT offered.tag_id, count(*) AS total
			FROM offered JOIN auto_service_points s ON s.id = offered.point_id AND s.is_active
			GROUP BY offered.tag_id
		)
		SELECT
			t.id::text, t.kind, t.slug, t.name_ru, t.work_level, t.work_group, t.sort_order,
			t.default_interval_km, t.default_interval_months, COALESCE(t.service_category, ''),
			COALESCE(counts.total, 0),
			COALESCE((
				SELECT jsonb_agg(jsonb_build_object('id', a.id, 'alias', a.alias, 'locale', a.locale) ORDER BY a.normalized)
				FROM tag_aliases a WHERE a.tag_id = t.id
			), '[]'::jsonb)
		FROM tags t
		LEFT JOIN counts ON counts.tag_id = t.id
		WHERE t.is_active AND t.kind IN ('specialization', 'vehicle_make')
		ORDER BY t.sort_order, t.name_ru, t.slug
	`)
	if err != nil {
		return nil, fmt.Errorf("list dictionary tags: %w", err)
	}
	tags, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Tag, error) {
		var tag Tag
		var aliases []byte
		if err := row.Scan(
			&tag.ID, &tag.Kind, &tag.Slug, &tag.NameRU, &tag.Level, &tag.WorkGroup, &tag.SortOrder,
			&tag.DefaultIntervalKM, &tag.DefaultIntervalMonths, &tag.ServiceCategory, &tag.ServicesCount, &aliases,
		); err != nil {
			return nil, err
		}
		return &tag, json.Unmarshal(aliases, &tag.Aliases)
	})
	if err != nil {
		return nil, fmt.Errorf("scan dictionary tags: %w", err)
	}
	return tags, nil
}

func (d *Dictionary) addAlias(ctx context.Context, tagID string, input aliasInput) (Alias, error) {
	var alias Alias
	err := d.pool.QueryRow(ctx, `
		INSERT INTO tag_aliases (tag_id, alias, normalized, locale)
		SELECT t.id, $2, $3, $4 FROM tags t
		WHERE t.id = $1::uuid AND t.is_active AND t.kind IN ('specialization', 'vehicle_make')
		RETURNING id::text, alias, locale
	`, tagID, input.Alias, textmatch.Normalize(input.Alias), input.Locale).Scan(&alias.ID, &alias.Alias, &alias.Locale)
	if errors.Is(err, pgx.ErrNoRows) {
		return Alias{}, echo.NewHTTPError(http.StatusNotFound, "Tag not found")
	}
	var databaseError *pgconn.PgError
	if errors.As(err, &databaseError) && databaseError.Code == "23505" {
		return Alias{}, echo.NewHTTPError(http.StatusConflict, "The tag already has this alias")
	}
	if err != nil {
		return Alias{}, fmt.Errorf("add tag alias: %w", err)
	}
	d.invalidate()
	return alias, nil
}

func (d *Dictionary) deleteAlias(ctx context.Context, tagID, aliasID string) error {
	result, err := d.pool.Exec(ctx, `DELETE FROM tag_aliases WHERE id = $1::uuid AND tag_id = $2::uuid`, aliasID, tagID)
	if err != nil {
		return fmt.Errorf("delete tag alias: %w", err)
	}
	if result.RowsAffected() == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "Alias not found")
	}
	d.invalidate()
	return nil
}
