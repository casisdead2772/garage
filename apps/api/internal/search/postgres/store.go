package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/onlinebooking"
	"pasat/apps/api/internal/openinghours"
	"pasat/apps/api/internal/search"
)

// TODO: Restore moderation filtering after the skeleton stage; all tag links are currently treated as verified.
const resultColumns = `
		s.id::text, s.name, COALESCE(s.name_ru, ''), s.category,
		COALESCE(s.phone_normalized, s.phone, ''), COALESCE(s.address, ''), s.city,
		ST_Y(s.location::geometry), ST_X(s.location::geometry),
		COALESCE(s.website, ''), COALESCE(s.opening_hours, ''),
		COALESCE(s.description, ''), COALESCE(s.brand, ''), COALESCE(s.image_url, ''),
		s.time_zone, COALESCE(s.price_category, ''), s.booking_mode, ` + onlinebooking.Column + `, ` + onlinebooking.DayColumn + `,
		s.claim_status, s.verification_status, s.quality_flags,
		COALESCE((
			SELECT jsonb_agg(jsonb_build_object('kind', t.kind, 'slug', t.slug, 'name_ru', t.name_ru, 'level', t.work_level) ORDER BY t.name_ru)
			FROM auto_service_point_tags pt
			JOIN tags t ON t.id = pt.tag_id AND t.is_active
			WHERE pt.auto_service_point_id = s.id
		), '[]'::jsonb),
		COALESCE(src.source_url, ''), COALESCE(src.source_attribution, ''), s.updated_at, opening_hours.rules`

const resultJoins = `
	LEFT JOIN LATERAL (
		SELECT source_url, source_attribution
		FROM auto_service_point_sources
		WHERE auto_service_point_id = s.id
		ORDER BY retrieved_at DESC
		LIMIT 1
	) src ON true
` + openinghours.RulesLateralJoin

type rowScanner interface {
	Scan(dest ...any) error
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// scoring runs a query over all matching points. The planner cannot estimate the matched sets
// and would pick nested loops over thousands of rows, seconds instead of milliseconds.
func scoring(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT set_config('enable_nestloop', 'off', true), set_config('jit', 'off', true)`)
	if err != nil {
		return fmt.Errorf("prepare search scoring: %w", err)
	}
	return nil
}

func (s *Store) begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("begin auto service point search: %w", err)
	}
	return tx, nil
}

func (s *Store) Count(ctx context.Context, query search.Query, plan search.Plan, at time.Time) (int, error) {
	tx, err := s.begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := scoring(ctx, tx); err != nil {
		return 0, err
	}
	sql, args := scoredPoints(query, plan, at)
	var total int
	if err := tx.QueryRow(ctx, sql+" SELECT count(*) FROM scored", args.values...).Scan(&total); err != nil {
		return 0, fmt.Errorf("count auto service points: %w", err)
	}
	return total, nil
}

func (s *Store) Bookable(ctx context.Context, query search.Query, plan search.Plan, at time.Time, limit int) ([]search.Candidate, error) {
	tx, err := s.begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := scoring(ctx, tx); err != nil {
		return nil, err
	}
	plan.FreeIDs, plan.FreeOnIDs, plan.Soon = nil, nil, nil
	sql, args := scoredPoints(query, plan, at)
	rows, err := tx.Query(ctx, sql+fmt.Sprintf(`
		SELECT s.id::text, COALESCE((%s -> 0 ->> 'duration_minutes')::integer, 0)
		FROM scored JOIN auto_service_points s ON s.id = scored.id
		WHERE (%s) IN ('slots', 'both') OR %s
		ORDER BY scored.score DESC, scored.distance_meters, s.id
		LIMIT %s
	`, matchedOffers(plan, args), onlinebooking.Column, onlinebooking.DayColumn, args.add(limit)), args.values...)
	if err != nil {
		return nil, fmt.Errorf("find bookable auto service points: %w", err)
	}
	candidates, err := pgx.CollectRows(rows, pgx.RowToStructByPos[search.Candidate])
	if err != nil {
		return nil, fmt.Errorf("scan bookable auto service points: %w", err)
	}
	return candidates, nil
}

// pagePositions selects one point more than the limit, to know whether there is a next page.
func pagePositions(ctx context.Context, tx pgx.Tx, query search.Query, plan search.Plan, at time.Time) ([]search.Position, int, error) {
	if err := scoring(ctx, tx); err != nil {
		return nil, 0, err
	}
	sql, args := scoredPoints(query, plan, at)
	after := ""
	if cursor := query.Cursor; cursor != nil {
		after = fmt.Sprintf("WHERE (-score, distance_meters, id) > (-(%s::float8), %s::float8, %s::uuid)",
			args.add(cursor.Score), args.add(cursor.DistanceMeters), args.add(cursor.ID))
	}
	rows, err := tx.Query(ctx, sql+fmt.Sprintf(`
		SELECT score, distance_meters, id::text, (SELECT count(*) FROM scored)
		FROM scored
		%s
		ORDER BY score DESC, distance_meters, id
		LIMIT %s
	`, after, args.add(query.Limit+1)), args.values...)
	if err != nil {
		return nil, 0, fmt.Errorf("rank auto service points: %w", err)
	}
	total := 0
	positions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (search.Position, error) {
		var position search.Position
		return position, row.Scan(&position.Score, &position.DistanceMeters, &position.ID, &total)
	})
	if err != nil {
		return nil, 0, fmt.Errorf("scan ranked auto service points: %w", err)
	}
	return positions, total, nil
}

func (s *Store) Search(ctx context.Context, query search.Query, plan search.Plan, at time.Time) (search.Page, *search.Position, error) {
	// Both statements read one snapshot, so the total and the items agree.
	tx, err := s.begin(ctx)
	if err != nil {
		return search.Page{}, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	positions, total, err := pagePositions(ctx, tx, query, plan, at)
	if err != nil {
		return search.Page{}, nil, err
	}
	page := search.Page{Items: make([]search.Result, 0, len(positions)), Total: total}
	if len(positions) == 0 {
		return page, nil, nil
	}
	hasMore := len(positions) > query.Limit
	positions = positions[:min(len(positions), query.Limit)]
	last := &positions[len(positions)-1]
	if !hasMore {
		last = nil
	}

	if _, err := tx.Exec(ctx, `SELECT set_config('enable_nestloop', 'on', true)`); err != nil {
		return search.Page{}, nil, fmt.Errorf("prepare search details: %w", err)
	}
	args := &arguments{}
	ids := make([]string, len(positions))
	for index, position := range positions {
		ids[index] = position.ID
	}
	idList := args.add(ids)
	rows, err := tx.Query(ctx, fmt.Sprintf(`
		SELECT %s, %s
		FROM unnest(%s::uuid[]) WITH ORDINALITY AS selected(id, position)
		JOIN auto_service_points s ON s.id = selected.id
		%s
		ORDER BY selected.position
	`, resultColumns, matchedOffers(plan, args), idList, resultJoins), args.values...)
	if err != nil {
		return search.Page{}, nil, fmt.Errorf("list auto service points: %w", err)
	}
	defer rows.Close()
	for index := 0; rows.Next(); index++ {
		var offers []byte
		point, err := scanResult(rows, &offers)
		if err != nil {
			return search.Page{}, nil, fmt.Errorf("scan auto service point: %w", err)
		}
		if err := json.Unmarshal(offers, &point.MatchedOffers); err != nil {
			return search.Page{}, nil, fmt.Errorf("decode matched offers: %w", err)
		}
		point.Score = positions[index].Score
		point.DistanceMeters = resultDistance(positions[index].DistanceMeters, query.Radius != nil, point.QualityFlags)
		page.Items = append(page.Items, point)
	}
	if err := rows.Err(); err != nil {
		return search.Page{}, nil, fmt.Errorf("iterate auto service points: %w", err)
	}
	return page, last, nil
}

// resultDistance is empty for a card placed at the centre of its city: the distance would be false.
func resultDistance(distance float64, hasGeoposition bool, flags []string) *float64 {
	if !hasGeoposition || slices.Contains(flags, "approximate_location") {
		return nil
	}
	return &distance
}

func scanResult(row rowScanner, extraDest ...any) (search.Result, error) {
	var result search.Result
	var tagsJSON, openingHoursRulesJSON []byte
	result.Tags = make([]search.ServiceTag, 0)
	dest := []any{
		&result.ID, &result.Name, &result.NameRU, &result.Category,
		&result.Phone, &result.Address, &result.City,
		&result.Latitude, &result.Longitude, &result.Website, &result.OpeningHours,
		&result.Description, &result.Brand, &result.ImageURL,
		&result.TimeZone, &result.PriceCategory, &result.BookingMode, &result.OnlineBooking, &result.DayBooking,
		&result.ClaimStatus, &result.VerificationStatus, &result.QualityFlags, &tagsJSON,
		&result.SourceURL, &result.SourceAttribution, &result.UpdatedAt, &openingHoursRulesJSON,
	}
	dest = append(dest, extraDest...)
	err := row.Scan(dest...)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(tagsJSON, &result.Tags); err != nil {
		return result, fmt.Errorf("decode service tags: %w", err)
	}
	rules, err := openinghours.DecodeRules(openingHoursRulesJSON)
	if err != nil {
		return result, err
	}
	result.OpeningHoursRules = rules
	result.OpeningHours = openinghours.Display(result.OpeningHours, rules)
	return result, nil
}
