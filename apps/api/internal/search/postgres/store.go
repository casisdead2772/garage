package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/openinghours"
	"pasat/apps/api/internal/search"
)

// TODO: Restore moderation filtering after the skeleton stage; all tag links are currently treated as verified.
const resultSelection = `
	SELECT
		s.id::text, s.name, COALESCE(s.name_ru, ''), s.category,
		COALESCE(s.phone_normalized, s.phone, ''), COALESCE(s.address, ''), s.city,
		ST_Y(s.location::geometry), ST_X(s.location::geometry),
		COALESCE(s.website, ''), COALESCE(s.opening_hours, ''),
		COALESCE(s.description, ''), COALESCE(s.brand, ''), COALESCE(s.image_url, ''),
		s.time_zone, COALESCE(s.price_category, ''), s.booking_mode,
		s.claim_status, s.verification_status, s.quality_flags,
		COALESCE((
			SELECT jsonb_agg(jsonb_build_object('kind', t.kind, 'slug', t.slug, 'name_ru', t.name_ru, 'level', t.work_level) ORDER BY t.name_ru)
			FROM auto_service_point_tags pt
			JOIN tags t ON t.id = pt.tag_id AND t.is_active
			WHERE pt.auto_service_point_id = s.id
		), '[]'::jsonb),
		COALESCE(src.source_url, ''), COALESCE(src.source_attribution, ''), s.updated_at, opening_hours.rules
	FROM auto_service_points s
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
	pool     *pgxpool.Pool
	language string
}

func NewStore(pool *pgxpool.Pool, configuredLanguage ...string) *Store {
	language := "polish"
	if len(configuredLanguage) > 0 && configuredLanguage[0] != "" {
		language = configuredLanguage[0]
	}
	return &Store{pool: pool, language: language}
}

func (s *Store) Search(ctx context.Context, query search.Query) (search.Page, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return search.Page{}, fmt.Errorf("begin auto service point list: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	scoredQuery, args := scoredPointsQueryWithLanguage(query, s.language)
	var total int
	countQuery := scoredQuery + " SELECT count(*) FROM scored_points"
	if err := tx.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return search.Page{}, fmt.Errorf("count auto service points: %w", err)
	}

	listArgs := append([]any(nil), args...)
	cursorCondition := ""
	if query.Cursor != nil {
		listArgs = append(listArgs,
			query.Cursor.Rank, query.Cursor.DistanceMeters, query.Cursor.VerificationRank, query.Cursor.CompletenessRank, query.Cursor.ID,
		)
		position := len(listArgs) - 4
		cursorCondition = fmt.Sprintf(`
			WHERE (-search_rank, distance_meters, -verification_rank, -completeness_rank, id) > (
				-$%[1]d::double precision, $%[2]d::double precision,
				-$%[3]d::integer, -$%[4]d::integer, $%[5]d::uuid
			)
		`, position, position+1, position+2, position+3, position+4)
	}
	listArgs = append(listArgs, query.Limit+1)
	limitPosition := len(listArgs)
	listQuery := scoredQuery + fmt.Sprintf(`
		, ranked_points AS (
			SELECT * FROM scored_points
			%s
			ORDER BY search_rank DESC, distance_meters, verification_rank DESC, completeness_rank DESC, id
			LIMIT $%d
		), selected_points AS (
	`, cursorCondition, limitPosition) + resultSelection + `
			JOIN ranked_points ranked ON ranked.id = s.id
		)
		SELECT
			selected_points.*, ranked.search_rank, ranked.distance_meters,
			ranked.verification_rank, ranked.completeness_rank
		FROM selected_points
		JOIN ranked_points ranked ON ranked.id = selected_points.id::uuid
		ORDER BY ranked.search_rank DESC, ranked.distance_meters,
			ranked.verification_rank DESC, ranked.completeness_rank DESC, ranked.id
	`

	rows, err := tx.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return search.Page{}, fmt.Errorf("list auto service points: %w", err)
	}
	defer rows.Close()

	items := make([]search.Result, 0, query.Limit)
	lastCursor := search.Cursor{}
	hasMore := false
	for rows.Next() {
		position := search.Cursor{}
		point, err := scanResult(
			rows, &position.Rank, &position.DistanceMeters, &position.VerificationRank, &position.CompletenessRank,
		)
		if err != nil {
			return search.Page{}, fmt.Errorf("scan auto service point: %w", err)
		}
		point.DistanceMeters = resultDistance(position.DistanceMeters, query.Radius != nil)
		if len(items) == query.Limit {
			hasMore = true
			continue
		}
		items = append(items, point)
		position.ID = point.ID
		lastCursor = position
	}
	if err := rows.Err(); err != nil {
		return search.Page{}, fmt.Errorf("iterate auto service points: %w", err)
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return search.Page{}, fmt.Errorf("commit auto service point list: %w", err)
	}

	var nextCursor *string
	if hasMore {
		lastCursor.Version = search.CursorVersion
		lastCursor.FilterHash = query.FilterHash
		encoded, err := search.EncodeCursor(lastCursor)
		if err != nil {
			return search.Page{}, err
		}
		nextCursor = &encoded
	}
	return search.Page{Items: items, Total: total, NextCursor: nextCursor}, nil
}

func resultDistance(distance float64, hasGeoposition bool) *float64 {
	if !hasGeoposition {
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
		&result.TimeZone, &result.PriceCategory, &result.BookingMode,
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
