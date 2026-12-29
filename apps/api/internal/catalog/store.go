package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/onlinebooking"
	"pasat/apps/api/internal/openinghours"
	"pasat/apps/api/internal/serviceoffers"
)

// TODO: Restore moderation filtering after the skeleton stage; all tag links are currently treated as verified.
const autoServicePointSelection = `
	SELECT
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
		COALESCE((
			SELECT jsonb_agg(jsonb_build_object(
				'id', offer.id, 'auto_service_point_id', offer.auto_service_point_id,
				'work', CASE WHEN work.id IS NULL THEN NULL ELSE jsonb_build_object(
					'id', work.id, 'slug', work.slug, 'name_ru', work.name_ru, 'level', work.work_level
				) END,
				'name', offer.name, 'description', offer.description,
				'duration_minutes', offer.duration_minutes,
				'price_kind', offer.price_kind, 'price_minor', offer.price_minor,
				'price_to_minor', offer.price_to_minor, 'currency', offer.currency,
				'price_includes', offer.price_includes, 'price_conditions', offer.price_conditions,
				'price_updated_at', offer.price_updated_at,
				'price_source_type', offer.price_source_type,
				'price_source_url', offer.price_source_url,
				'price_source_retrieved_at', offer.price_source_retrieved_at,
				'price_source_attribution', offer.price_source_attribution,
				'is_active', offer.is_active, 'created_at', offer.created_at, 'updated_at', offer.updated_at
			) ORDER BY lower(offer.name), offer.name, offer.id)
			FROM services offer
			LEFT JOIN tags work ON work.id = offer.work_tag_id
			WHERE offer.auto_service_point_id = s.id AND offer.is_active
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
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) get(ctx context.Context, id string) (AutoServicePoint, error) {
	point, err := scanAutoServicePoint(s.pool.QueryRow(
		ctx,
		autoServicePointSelection+" WHERE s.id = $1 AND s.is_active",
		id,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return AutoServicePoint{}, errAutoServicePointNotFound
	}
	return point, err
}

// TODO: Restore moderation filtering after the skeleton stage; all tag links are currently public.
func (s *Store) listPublicTags(ctx context.Context, kind string) ([]ServiceTag, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT t.kind, t.slug, t.name_ru, t.work_level
		FROM tags t
		JOIN auto_service_point_tags pt ON pt.tag_id = t.id
		JOIN auto_service_points s ON s.id = pt.auto_service_point_id AND s.is_active
		WHERE t.kind = $1 AND t.is_active
		ORDER BY t.name_ru, t.slug
	`, kind)
	if err != nil {
		return nil, fmt.Errorf("list public %s tags: %w", kind, err)
	}
	defer rows.Close()

	items := make([]ServiceTag, 0)
	for rows.Next() {
		var tag ServiceTag
		if err := rows.Scan(&tag.Kind, &tag.Slug, &tag.NameRU, &tag.Level); err != nil {
			return nil, fmt.Errorf("scan public %s tag: %w", kind, err)
		}
		items = append(items, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate public %s tags: %w", kind, err)
	}
	return items, nil
}

func scanAutoServicePoint(row rowScanner) (AutoServicePoint, error) {
	var point AutoServicePoint
	var tagsJSON, servicesJSON, openingHoursRulesJSON []byte
	point.Tags = make([]ServiceTag, 0)
	point.Services = make([]serviceoffers.Offer, 0)
	err := row.Scan(
		&point.ID, &point.Name, &point.NameRU, &point.Category,
		&point.Phone, &point.Address, &point.City,
		&point.Latitude, &point.Longitude, &point.Website, &point.OpeningHours,
		&point.Description, &point.Brand, &point.ImageURL,
		&point.TimeZone, &point.PriceCategory, &point.BookingMode, &point.OnlineBooking, &point.DayBooking,
		&point.ClaimStatus, &point.VerificationStatus, &point.QualityFlags, &tagsJSON, &servicesJSON,
		&point.SourceURL, &point.SourceAttribution, &point.UpdatedAt, &openingHoursRulesJSON,
	)
	if err != nil {
		return point, err
	}
	if err := json.Unmarshal(tagsJSON, &point.Tags); err != nil {
		return point, fmt.Errorf("decode service tags: %w", err)
	}
	if err := json.Unmarshal(servicesJSON, &point.Services); err != nil {
		return point, fmt.Errorf("decode service offers: %w", err)
	}
	rules, err := openinghours.DecodeRules(openingHoursRulesJSON)
	if err != nil {
		return point, err
	}
	point.OpeningHoursRules = rules
	point.OpeningHours = openinghours.Display(point.OpeningHours, rules)
	return point, nil
}
