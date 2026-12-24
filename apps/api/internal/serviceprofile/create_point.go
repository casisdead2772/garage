package serviceprofile

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/members"
	"pasat/apps/api/internal/request"
	"pasat/apps/api/internal/searchindex"
)

// approximateLocationFlag marks a card whose coordinates are only the city
// centre. It is public in quality_flags, so that no screen shows a distance or
// a map pin that nobody confirmed. Saving a real location removes it.
const approximateLocationFlag = "approximate_location"

// newPointInput is what an owner fills in to add a service. The API never
// geocodes the address: coordinates come from the owner's device, or they are a
// default for the city and location_approximate says so.
type newPointInput struct {
	Name                string   `json:"name"`
	Category            string   `json:"category"`
	Address             string   `json:"address"`
	City                string   `json:"city"`
	Phone               string   `json:"phone"`
	Latitude            *float64 `json:"latitude"`
	Longitude           *float64 `json:"longitude"`
	LocationApproximate bool     `json:"location_approximate"`
	TimeZone            string   `json:"time_zone"`
}

type createPointInput struct {
	newPointInput
	// IgnoreDuplicates is set after the owner has seen the similar services.
	IgnoreDuplicates bool `json:"ignore_duplicates"`
}

func (input newPointInput) normalize() (adminCreatePointInput, error) {
	point := adminCreatePointInput{
		Name: input.Name, Category: input.Category, Address: input.Address, City: input.City,
		Phone: input.Phone, Latitude: input.Latitude, Longitude: input.Longitude, TimeZone: input.TimeZone,
	}
	if err := point.normalize(); err != nil {
		return point, err
	}
	if len([]rune(point.Name)) > 300 || len([]rune(point.Address)) > 500 || len([]rune(point.City)) > 100 {
		return point, echo.NewHTTPError(http.StatusBadRequest, "Name, address or city is too long")
	}
	if strings.TrimSpace(input.City) == "" {
		return point, echo.NewHTTPError(http.StatusBadRequest, "City must not be empty")
	}
	if point.Phone == "" {
		return point, echo.NewHTTPError(http.StatusBadRequest, "Phone is required")
	}
	return point, nil
}

func (h *Handler) FindDuplicates(c echo.Context) error {
	var input newPointInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	point, err := input.normalize()
	if err != nil {
		return err
	}
	items, err := h.service().store.FindDuplicates(c.Request().Context(), h.pool, point, input.LocationApproximate)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) CreatePoint(c echo.Context) error {
	var input createPointInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	normalized, err := input.normalize()
	if err != nil {
		return err
	}
	point, err := h.service().CreateOwnedPoint(
		c.Request().Context(), auth.PrincipalFromContext(c).UserID,
		normalized, input.LocationApproximate, input.IgnoreDuplicates,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, point)
}

// CreateOwnedPoint publishes a new card and makes its creator the owner.
//
// TODO: Before public launch confirm the phone of a new card with a code, limit
// the number of services per account and add a moderation queue (PLAN.md,
// section 4). Until then such cards stay "unverified".
func (s *Service) CreateOwnedPoint(
	ctx context.Context,
	userID string,
	input adminCreatePointInput,
	approximate, ignoreDuplicates bool,
) (Point, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Point{}, fmt.Errorf("begin service point creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// A double click must find the card created by the first request.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('create-point:' || $1, 0))`, input.Phone); err != nil {
		return Point{}, fmt.Errorf("lock service point creation: %w", err)
	}
	if !ignoreDuplicates {
		duplicates, err := s.store.FindDuplicates(ctx, tx, input, approximate)
		if err != nil {
			return Point{}, err
		}
		if len(duplicates) > 0 {
			return Point{}, echo.NewHTTPError(http.StatusConflict, "Similar services already exist")
		}
	}

	pointID, err := s.store.CreateAdminPoint(ctx, tx, input, resolvedOpeningHours{}, &input.Phone, nil, nil)
	if err != nil {
		return Point{}, err
	}
	flags := []string{}
	if approximate {
		flags = append(flags, approximateLocationFlag)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE auto_service_points SET created_by = $2::uuid, quality_flags = $3, booking_mode = 'both' WHERE id = $1::uuid
	`, pointID, userID, flags); err != nil {
		return Point{}, fmt.Errorf("save service point creator: %w", err)
	}
	if err := s.store.CreatePointSource(ctx, tx, pointID, "owner_manual", "Добавлено владельцем сервиса"); err != nil {
		return Point{}, fmt.Errorf("create service point source: %w", err)
	}
	if err := members.ClaimPoint(ctx, tx, pointID, userID, userID, members.EventCreated); err != nil {
		return Point{}, err
	}
	point, err := s.store.LoadPoint(ctx, tx, userID, pointID)
	if err != nil {
		return Point{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Point{}, fmt.Errorf("commit service point creation: %w", err)
	}
	return point, nil
}

type locationInput struct {
	UpdatedAt string   `json:"updated_at"`
	Address   string   `json:"address"`
	City      string   `json:"city"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// UpdateLocation lets the owner or a manager correct the address and, when
// coordinates are sent, the exact place.
func (h *Handler) UpdateLocation(c echo.Context) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	var input locationInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	expectedUpdatedAt, err := parseExpectedUpdatedAt(input.UpdatedAt)
	if err != nil {
		return err
	}
	patch := adminLocationPatch{
		Address: nullableString{Set: true, Value: &input.Address}, City: nullableString{Set: true, Value: &input.City},
		Latitude: input.Latitude, Longitude: input.Longitude,
	}
	if err := patch.normalize(); err != nil {
		return err
	}

	ctx, userID, service := c.Request().Context(), auth.PrincipalFromContext(c).UserID, h.service()
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin location update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := service.store.LockManagedPoint(ctx, tx, pointID, userID, &expectedUpdatedAt); err != nil {
		return err
	}
	if err := service.store.UpdateLocation(ctx, tx, pointID, patch); err != nil {
		return err
	}
	point, err := service.store.LoadPoint(ctx, tx, userID, pointID)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit location update: %w", err)
	}
	return c.JSON(http.StatusOK, point)
}

// UpdateLocation keeps the approximate flag until real coordinates are saved.
func (s *Store) UpdateLocation(ctx context.Context, tx pgx.Tx, pointID string, patch adminLocationPatch) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_points SET
			address = COALESCE($2, address),
			city = COALESCE($3, city),
			street = CASE WHEN $7 THEN $8::text ELSE street END,
			housenumber = CASE WHEN $9 THEN $10::text ELSE housenumber END,
			postcode = CASE WHEN $11 THEN $12::text ELSE postcode END,
			location = CASE WHEN $4::float8 IS NULL THEN location
				ELSE ST_SetSRID(ST_MakePoint($5::float8, $4::float8), 4326)::geography END,
			quality_flags = CASE WHEN $4::float8 IS NULL THEN quality_flags
				ELSE array_remove(quality_flags, $6) END,
			updated_at = now()
		WHERE id = $1::uuid
	`, pointID, patch.Address.Value, patch.City.Value, patch.Latitude, patch.Longitude, approximateLocationFlag,
		patch.Street.Set, patch.Street.Value, patch.HouseNumber.Set, patch.HouseNumber.Value,
		patch.Postcode.Set, patch.Postcode.Value)
	if err != nil {
		return fmt.Errorf("update service point location: %w", err)
	}
	return searchindex.Points(ctx, tx, pointID)
}

func (h *Handler) AdminListHiddenPoints(c echo.Context) error {
	items, err := h.service().store.ListHiddenPoints(c.Request().Context(), h.pool)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (s *Store) ListHiddenPoints(ctx context.Context, db querier) ([]Point, error) {
	rows, err := db.Query(ctx, adminPointSelection+` WHERE NOT s.is_active ORDER BY s.updated_at DESC, s.id LIMIT 500`)
	if err != nil {
		return nil, fmt.Errorf("list hidden service points: %w", err)
	}
	defer rows.Close()
	items := make([]Point, 0)
	for rows.Next() {
		point, err := scanPoint(rows)
		if err != nil {
			return nil, fmt.Errorf("scan hidden service point: %w", err)
		}
		items = append(items, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hidden service points: %w", err)
	}
	return items, nil
}
