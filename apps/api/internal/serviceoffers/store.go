package serviceoffers

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/searchindex"
)

const offerSelection = `
	SELECT s.id::text, s.auto_service_point_id::text,
		w.id::text, w.slug, w.name_ru, w.work_level,
		s.name, s.description, s.duration_minutes,
		s.price_kind, s.price_minor, s.price_to_minor, COALESCE(s.currency, ''), s.price_includes, s.price_conditions,
		s.price_updated_at, s.price_updated_by::text,
		s.price_source_type, s.price_source_url, s.price_source_retrieved_at,
		s.price_source_attribution, s.price_source_sha256,
		s.is_active, s.created_at, s.updated_at
	FROM services s
	LEFT JOIN tags w ON w.id = s.work_tag_id
`

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type rowScanner interface {
	Scan(dest ...any) error
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) ListOffers(ctx context.Context, db querier, pointID string) ([]Offer, error) {
	rows, err := db.Query(ctx, offerSelection+`
		WHERE s.auto_service_point_id = $1::uuid
		ORDER BY lower(s.name), s.name, s.id
	`, pointID)
	if err != nil {
		return nil, fmt.Errorf("list service offers: %w", err)
	}
	defer rows.Close()

	items := make([]Offer, 0)
	for rows.Next() {
		offer, err := scanOffer(rows)
		if err != nil {
			return nil, fmt.Errorf("scan service offer: %w", err)
		}
		items = append(items, offer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service offers: %w", err)
	}
	return items, nil
}

// LockManagedPoint locks the point for a change of its price list. Staff see
// the list, but only the owner and managers change it.
func (s *Store) LockManagedPoint(ctx context.Context, tx pgx.Tx, userID, pointID string) error {
	role, err := memberRole(ctx, tx, userID, pointID, true)
	if err != nil {
		return err
	}
	if role != "owner" && role != "manager" {
		return echo.NewHTTPError(http.StatusForbidden, "Only the owner and managers can edit services and prices")
	}
	return nil
}

// LockPoint is used by administrators, who need no membership.
func (s *Store) LockPoint(ctx context.Context, tx pgx.Tx, pointID string) error {
	var id string
	err := tx.QueryRow(ctx, `SELECT id::text FROM auto_service_points WHERE id = $1::uuid FOR UPDATE`, pointID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return fmt.Errorf("lock service offer point: %w", err)
	}
	return nil
}

func memberRole(ctx context.Context, db querier, userID, pointID string, lock bool) (string, error) {
	query := `
		SELECT m.role
		FROM auto_service_points p
		JOIN auto_service_point_memberships m ON m.auto_service_point_id = p.id
		WHERE p.id = $1::uuid AND m.user_id = $2::uuid AND m.status = 'active'
			AND m.role IN ('owner', 'manager', 'staff')
	`
	if lock {
		query += ` FOR UPDATE OF p`
	}
	var role string
	err := db.QueryRow(ctx, query, pointID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return "", fmt.Errorf("check service offer membership: %w", err)
	}
	return role, nil
}

func (s *Store) LockActiveWork(ctx context.Context, tx pgx.Tx, workID string) error {
	var id string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM tags
		WHERE id = $1::uuid AND kind = 'specialization' AND is_active
		FOR UPDATE
	`, workID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return badRequest("work_id must identify an active specialization")
	}
	if err != nil {
		return fmt.Errorf("lock active service offer work: %w", err)
	}
	return nil
}

func (s *Store) CreateOffer(
	ctx context.Context,
	tx pgx.Tx,
	pointID string,
	input OfferInput,
	metadata priceMetadata,
) (Offer, error) {
	var offerID string
	err := tx.QueryRow(ctx, `
		INSERT INTO services (
			auto_service_point_id, work_tag_id, name, description, duration_minutes,
			price_kind, price_minor, price_to_minor, currency, price_includes, price_conditions,
			price_updated_at, price_updated_by, is_active
		) VALUES (
			$1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13::uuid, $14
		)
		RETURNING id::text
	`, pointID, input.WorkID, input.Name, input.Description, input.DurationMinutes,
		input.PriceKind, input.PriceMinor, input.PriceToMinor, input.Currency,
		input.PriceIncludes, input.PriceConditions, metadata.updatedAt, metadata.updatedBy, input.IsActive,
	).Scan(&offerID)
	if err != nil {
		return Offer{}, translateWriteError("create service offer", err)
	}
	if err := searchindex.Offers(ctx, tx, offerID); err != nil {
		return Offer{}, err
	}
	return loadOffer(ctx, tx, offerID)
}

func loadOffer(ctx context.Context, db querier, offerID string) (Offer, error) {
	offer, err := scanOffer(db.QueryRow(ctx, offerSelection+`WHERE s.id = $1::uuid`, offerID))
	if err != nil {
		return Offer{}, fmt.Errorf("load service offer: %w", err)
	}
	return offer, nil
}

func (s *Store) LockOffer(ctx context.Context, tx pgx.Tx, pointID, offerID string) (Offer, error) {
	offer, err := scanOffer(tx.QueryRow(ctx, offerSelection+`
		WHERE s.id = $1::uuid AND s.auto_service_point_id = $2::uuid
		FOR UPDATE OF s
	`, offerID, pointID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Offer{}, echo.NewHTTPError(http.StatusNotFound, "Service offer not found")
	}
	if err != nil {
		return Offer{}, fmt.Errorf("lock service offer: %w", err)
	}
	return offer, nil
}

func (s *Store) ReplaceOffer(
	ctx context.Context,
	tx pgx.Tx,
	pointID, offerID string,
	input OfferInput,
	metadata priceMetadata,
) (Offer, error) {
	var updatedID string
	err := tx.QueryRow(ctx, `
		UPDATE services SET
			work_tag_id = $3::uuid, name = $4, description = $5, duration_minutes = $6,
			price_kind = $7, price_minor = $8, price_to_minor = $9, currency = $10,
			price_includes = $11, price_conditions = $12,
			price_updated_at = $13, price_updated_by = $14::uuid,
			price_source_type = $15, price_source_url = $16, price_source_retrieved_at = $17,
			price_source_attribution = $18, price_source_sha256 = $19,
			import_managed = false, is_active = $20, updated_at = now()
		WHERE id = $1::uuid AND auto_service_point_id = $2::uuid
		RETURNING id::text
	`, offerID, pointID, input.WorkID, input.Name, input.Description, input.DurationMinutes,
		input.PriceKind, input.PriceMinor, input.PriceToMinor, input.Currency,
		input.PriceIncludes, input.PriceConditions, metadata.updatedAt, metadata.updatedBy,
		metadata.sourceType, metadata.sourceURL, metadata.retrievedAt, metadata.attribution,
		metadata.sha256, input.IsActive,
	).Scan(&updatedID)
	if err != nil {
		return Offer{}, translateWriteError("replace service offer", err)
	}
	if err := searchindex.Offers(ctx, tx, updatedID); err != nil {
		return Offer{}, err
	}
	return loadOffer(ctx, tx, updatedID)
}

func translateWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return echo.NewHTTPError(http.StatusConflict, "A service with this name already exists")
	}
	if errors.As(err, &pgErr) && (pgErr.Code == "23514" || pgErr.Code == "23503") {
		return badRequest("Service offer violates work, import or price constraints")
	}
	return fmt.Errorf("%s: %w", action, err)
}

func scanOffer(row rowScanner) (Offer, error) {
	var offer Offer
	var workID, workSlug, workName, workLevel *string
	err := row.Scan(
		&offer.ID, &offer.AutoServicePointID,
		&workID, &workSlug, &workName, &workLevel,
		&offer.Name, &offer.Description, &offer.DurationMinutes,
		&offer.PriceKind, &offer.PriceMinor, &offer.PriceToMinor,
		&offer.Currency, &offer.PriceIncludes, &offer.PriceConditions,
		&offer.PriceUpdatedAt, &offer.PriceUpdatedBy,
		&offer.PriceSourceType, &offer.PriceSourceURL, &offer.PriceSourceRetrievedAt,
		&offer.PriceSourceAttribution, &offer.PriceSourceSHA256,
		&offer.IsActive, &offer.CreatedAt, &offer.UpdatedAt,
	)
	if workID != nil {
		offer.Work = &Work{ID: *workID, Slug: *workSlug, NameRU: *workName, Level: *workLevel}
	}
	return offer, err
}
