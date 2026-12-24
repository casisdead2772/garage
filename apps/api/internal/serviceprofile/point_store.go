package serviceprofile

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/openinghours"
	"pasat/apps/api/internal/searchindex"
)

const pointSelection = `
	SELECT s.id::text, s.name, s.name_ru, s.category, s.brand,
		COALESCE(s.phone_normalized, s.phone), s.website, s.image_url, s.opening_hours, s.description,
		s.operator_name, s.address, s.street, s.housenumber, s.postcode, s.city, ST_Y(s.location::geometry), ST_X(s.location::geometry),
		s.time_zone, s.price_category, s.booking_mode, s.claim_status,
		s.verification_status, s.is_active, s.quality_flags, m.role, s.created_at, s.updated_at, opening_hours.rules
	FROM auto_service_points s
	JOIN auto_service_point_memberships m
		ON m.auto_service_point_id = s.id AND m.status = 'active'
` + openinghours.RulesLateralJoin

const adminPointSelection = `
	SELECT s.id::text, s.name, s.name_ru, s.category, s.brand,
		COALESCE(s.phone_normalized, s.phone), s.website, s.image_url, s.opening_hours, s.description,
		s.operator_name, s.address, s.street, s.housenumber, s.postcode, s.city, ST_Y(s.location::geometry), ST_X(s.location::geometry),
		s.time_zone, s.price_category, s.booking_mode, s.claim_status,
		s.verification_status, s.is_active, s.quality_flags, '', s.created_at, s.updated_at, opening_hours.rules
	FROM auto_service_points s
` + openinghours.RulesLateralJoin

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type rowScanner interface {
	Scan(dest ...any) error
}

// Store contains PostgreSQL queries and row scanning. Callers provide either a
// pool or an existing transaction; Store never opens or commits transactions.
type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) ListPoints(ctx context.Context, db querier, userID string) ([]Point, error) {
	rows, err := db.Query(ctx, pointSelection+`
		WHERE m.user_id = $1::uuid
		ORDER BY s.created_at, s.id
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list service cabinet points: %w", err)
	}
	defer rows.Close()

	items := make([]Point, 0)
	for rows.Next() {
		point, err := scanPoint(rows)
		if err != nil {
			return nil, fmt.Errorf("scan service cabinet point: %w", err)
		}
		items = append(items, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service cabinet points: %w", err)
	}
	return items, nil
}

// LockManagedPoint locks the point for a change of the card. Staff only see it.
func (s *Store) LockManagedPoint(
	ctx context.Context,
	tx pgx.Tx,
	pointID, userID string,
	expectedUpdatedAt *time.Time,
) error {
	var currentUpdatedAt time.Time
	var role string
	err := tx.QueryRow(ctx, `
		SELECT s.updated_at, m.role
		FROM auto_service_points s
		JOIN auto_service_point_memberships m ON m.auto_service_point_id = s.id
		WHERE s.id = $1::uuid AND m.user_id = $2::uuid AND m.status = 'active'
		FOR UPDATE OF s, m
	`, pointID, userID).Scan(&currentUpdatedAt, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return fmt.Errorf("lock managed service point: %w", err)
	}
	if role != "owner" && role != "manager" {
		return echo.NewHTTPError(http.StatusForbidden, "Only the owner and managers can edit the card")
	}
	if expectedUpdatedAt != nil && !currentUpdatedAt.Equal(*expectedUpdatedAt) {
		return echo.NewHTTPError(http.StatusConflict, "Auto service point was changed; refresh and try again")
	}
	return nil
}

func (s *Store) ReplaceOpeningHoursRules(
	ctx context.Context,
	tx pgx.Tx,
	pointID string,
	resolved resolvedOpeningHours,
) error {
	if !resolved.ReplaceRules {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM auto_service_point_opening_hours WHERE point_id = $1::uuid`, pointID); err != nil {
		return fmt.Errorf("clear service point opening hours rules: %w", err)
	}
	for _, rule := range resolved.Rules {
		if _, err := tx.Exec(ctx, `
			INSERT INTO auto_service_point_opening_hours (point_id, weekday, is_closed, opens_at, closes_at)
			VALUES ($1::uuid, $2, $3, $4::time, $5::time)
		`, pointID, rule.Weekday, rule.IsClosed, rule.OpensAt, rule.ClosesAt); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
				return echo.NewHTTPError(http.StatusConflict, "Opening hours intervals overlap; refresh and try again")
			}
			return fmt.Errorf("replace service point opening hours rules: %w", err)
		}
	}
	return nil
}

func (s *Store) UpdateManagedPoint(
	ctx context.Context,
	tx pgx.Tx,
	pointID, userID string,
	input updatePointInput,
	resolvedHours resolvedOpeningHours,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_points s SET
			phone = CASE WHEN $3 THEN $4::text ELSE phone END,
			phone_normalized = CASE WHEN $3 THEN $4::text ELSE phone_normalized END,
			website = CASE WHEN $5 THEN $6::text ELSE website END,
			opening_hours = CASE WHEN $7 THEN $8::text ELSE opening_hours END,
			opening_hours_origin = CASE WHEN $11 THEN 'manual' ELSE opening_hours_origin END,
			description = CASE WHEN $9 THEN $10::text ELSE description END,
			updated_at = now()
		WHERE s.id = $1::uuid AND EXISTS (
			SELECT 1 FROM auto_service_point_memberships m
			WHERE m.auto_service_point_id = s.id AND m.user_id = $2::uuid
				AND m.status = 'active' AND m.role IN ('owner', 'manager')
		)
	`, pointID, userID,
		input.Phone.Set, input.Phone.Value,
		input.Website.Set, input.Website.Value,
		resolvedHours.Changed, resolvedHours.Value,
		input.Description.Set, input.Description.Value,
		resolvedHours.Changed,
	)
	if err != nil {
		return err
	}
	if input.Phone.Set {
		if err := s.SetPrimaryPhone(ctx, tx, pointID, input.Phone.Value); err != nil {
			return err
		}
	}
	return searchindex.Points(ctx, tx, pointID)
}

func (s *Store) LockAdminPoint(ctx context.Context, tx pgx.Tx, pointID string) (time.Time, error) {
	var lockedID string
	var currentUpdatedAt time.Time
	err := tx.QueryRow(ctx, `
		SELECT id::text, updated_at FROM auto_service_points WHERE id = $1::uuid FOR UPDATE
	`, pointID).Scan(&lockedID, &currentUpdatedAt)
	return currentUpdatedAt, err
}

func (s *Store) UpdateAdminPoint(
	ctx context.Context,
	tx pgx.Tx,
	pointID string,
	input adminUpdatePointInput,
	resolvedHours resolvedOpeningHours,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_points SET
			name = CASE WHEN $2 THEN $3::text ELSE name END,
			name_ru = CASE WHEN $4 THEN $5::text ELSE name_ru END,
			category = CASE WHEN $6 THEN $7::text ELSE category END,
			brand = CASE WHEN $8 THEN $9::text ELSE brand END,
			phone = CASE WHEN $10 THEN $11::text ELSE phone END,
			phone_normalized = CASE WHEN $10 THEN $11::text ELSE phone_normalized END,
			website = CASE WHEN $12 THEN $13::text ELSE website END,
			opening_hours = CASE WHEN $14 THEN $15::text ELSE opening_hours END,
			opening_hours_origin = CASE WHEN $20 THEN 'manual' ELSE opening_hours_origin END,
			description = CASE WHEN $16 THEN $17::text ELSE description END,
			price_category = CASE WHEN $18 THEN $19::text ELSE price_category END,
			is_active = COALESCE($21::boolean, is_active),
			time_zone = COALESCE($22, time_zone),
			booking_mode = COALESCE($23, booking_mode),
			quality_flags = CASE WHEN $23::text IS NULL OR $26 = ANY(quality_flags) THEN quality_flags
				ELSE array_append(quality_flags, $26) END,
			verification_status = COALESCE($24, verification_status),
			operator_name = CASE WHEN $27 THEN $25::text ELSE operator_name END,
			updated_at = now()
		WHERE id = $1::uuid
	`, pointID,
		input.Name.Set, input.Name.Value,
		input.NameRU.Set, input.NameRU.Value,
		input.Category.Set, input.Category.Value,
		input.Brand.Set, input.Brand.Value,
		input.Phone.Set, input.Phone.Value,
		input.Website.Set, input.Website.Value,
		resolvedHours.Changed, resolvedHours.Value,
		input.Description.Set, input.Description.Value,
		input.PriceCategory.Set, input.PriceCategory.Value,
		resolvedHours.Changed, input.IsActive,
		input.TimeZone.Value, input.BookingMode.Value, input.VerificationStatus.Value,
		input.OperatorName.Value, bookings.ManualModeFlag, input.OperatorName.Set,
	)
	if err != nil {
		return fmt.Errorf("update admin service point: %w", err)
	}
	if input.Phone.Set {
		if err := s.SetPrimaryPhone(ctx, tx, pointID, input.Phone.Value); err != nil {
			return err
		}
	}
	if !input.adminLocationPatch.set() {
		return searchindex.Points(ctx, tx, pointID)
	}
	return s.UpdateLocation(ctx, tx, pointID, input.adminLocationPatch)
}

func (s *Store) CreateAdminPoint(
	ctx context.Context,
	tx pgx.Tx,
	input adminCreatePointInput,
	resolvedHours resolvedOpeningHours,
	phone, website, description *string,
) (string, error) {
	var pointID string
	err := tx.QueryRow(ctx, `
		INSERT INTO auto_service_points (
			name, name_ru, category, brand, phone, phone_normalized, website,
			opening_hours, opening_hours_origin, description, price_category,
			address, city, location, time_zone
		) VALUES (
			$1, NULLIF($2, ''), $3, NULLIF($4, ''), $5, $5, $6,
			$7, 'manual', $8, NULLIF($9, ''),
			$10, $11,
			ST_SetSRID(ST_MakePoint($12, $13), 4326)::geography, $14
		)
		RETURNING id::text
	`, input.Name, input.NameRU, input.Category, input.Brand, phone, website,
		resolvedHours.Value, description, input.PriceCategory,
		input.Address, input.City, *input.Longitude, *input.Latitude, input.TimeZone,
	).Scan(&pointID)
	if err != nil {
		return "", fmt.Errorf("create admin service point: %w", err)
	}
	if err := s.SetPrimaryPhone(ctx, tx, pointID, phone); err != nil {
		return "", err
	}
	return pointID, searchindex.Points(ctx, tx, pointID)
}

func (s *Store) CreatePointSource(ctx context.Context, tx pgx.Tx, pointID, source, attribution string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO auto_service_point_sources (
			auto_service_point_id, source, external_id, source_url,
			source_attribution, source_license, source_license_url, retrieved_at
		) VALUES (
			$1::uuid, $2, $1, '', $3, 'not stated', '', now()
		)
	`, pointID, source, attribution)
	return err
}

func (s *Store) LoadPoint(ctx context.Context, db querier, userID, pointID string) (Point, error) {
	point, err := scanPoint(db.QueryRow(ctx, pointSelection+`
		WHERE s.id = $1::uuid AND m.user_id = $2::uuid
	`, pointID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Point{}, echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return Point{}, fmt.Errorf("load service cabinet point: %w", err)
	}
	return point, nil
}

func (s *Store) LoadAdminPoint(ctx context.Context, db querier, pointID string) (Point, error) {
	point, err := scanPoint(db.QueryRow(ctx, adminPointSelection+`
		WHERE s.id = $1::uuid
	`, pointID))
	if err != nil {
		return Point{}, fmt.Errorf("load admin service point: %w", err)
	}
	return point, nil
}

func (s *Store) LockAdminPointPhoto(
	ctx context.Context,
	tx pgx.Tx,
	pointID string,
) (time.Time, *string, error) {
	var currentUpdatedAt time.Time
	var oldImageURL *string
	err := tx.QueryRow(ctx, `
		SELECT updated_at, image_url FROM auto_service_points WHERE id = $1::uuid FOR UPDATE
	`, pointID).Scan(&currentUpdatedAt, &oldImageURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil, echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return time.Time{}, nil, fmt.Errorf("lock admin service point photo: %w", err)
	}
	return currentUpdatedAt, oldImageURL, nil
}

func (s *Store) LoadPointPhoto(ctx context.Context, tx pgx.Tx, pointID string) (*string, error) {
	var oldImageURL *string
	if err := tx.QueryRow(ctx, `SELECT image_url FROM auto_service_points WHERE id = $1::uuid`, pointID).Scan(&oldImageURL); err != nil {
		return nil, fmt.Errorf("load current service point photo: %w", err)
	}
	return oldImageURL, nil
}

// UpdatePointPhoto removes the photo when imageURL is nil.
func (s *Store) UpdatePointPhoto(ctx context.Context, tx pgx.Tx, pointID string, imageURL *string) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_points SET image_url = $2, updated_at = now() WHERE id = $1::uuid
	`, pointID, imageURL)
	return err
}

func loadPoint(ctx context.Context, db querier, userID, pointID string) (Point, error) {
	return NewStore().LoadPoint(ctx, db, userID, pointID)
}

func loadAdminPoint(ctx context.Context, db querier, pointID string) (Point, error) {
	return NewStore().LoadAdminPoint(ctx, db, pointID)
}

func replaceOpeningHoursRules(ctx context.Context, tx pgx.Tx, pointID string, resolved resolvedOpeningHours) error {
	return NewStore().ReplaceOpeningHoursRules(ctx, tx, pointID, resolved)
}

func lockManagedPoint(ctx context.Context, tx pgx.Tx, pointID, userID string, expectedUpdatedAt *time.Time) error {
	return NewStore().LockManagedPoint(ctx, tx, pointID, userID, expectedUpdatedAt)
}

func scanPoint(row rowScanner) (Point, error) {
	var point Point
	var legacyOpeningHours *string
	var rulesJSON []byte
	err := row.Scan(
		&point.ID, &point.Name, &point.NameRU, &point.Category, &point.Brand,
		&point.Phone, &point.Website, &point.ImageURL, &legacyOpeningHours, &point.Description,
		&point.OperatorName, &point.Address, &point.Street, &point.HouseNumber, &point.Postcode, &point.City, &point.Latitude, &point.Longitude,
		&point.TimeZone, &point.PriceCategory, &point.BookingMode,
		&point.ClaimStatus, &point.VerificationStatus, &point.IsActive, &point.QualityFlags,
		&point.MembershipRole, &point.CreatedAt, &point.UpdatedAt, &rulesJSON,
	)
	if err != nil {
		return point, err
	}
	rules, err := openinghours.DecodeRules(rulesJSON)
	if err != nil {
		return point, err
	}
	point.OpeningHoursRules = rules
	if len(rules) > 0 {
		canonical := openinghours.Canonical(rules)
		point.OpeningHours = &canonical
	} else {
		point.OpeningHours = legacyOpeningHours
	}
	return point, nil
}
