package serviceprofile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

const adminTagRequestSelection = `
	SELECT s.id::text, COALESCE(NULLIF(s.name_ru, ''), s.name), s.is_active,
		COALESCE(pt.requested_by::text, ''), COALESCE(u.phone, ''), COALESCE(u.display_name, ''),
		t.id::text, t.kind, t.slug, t.name_ru, t.work_level, t.is_active,
		pt.status, pt.evidence, COALESCE(pt.verified_by::text, ''), pt.verified_at,
		pt.rejection_reason, pt.created_at
	FROM auto_service_point_tags pt
	JOIN auto_service_points s ON s.id = pt.auto_service_point_id
	JOIN tags t ON t.id = pt.tag_id
	LEFT JOIN users u ON u.id = pt.requested_by
`

const pointTagSelection = `
	SELECT t.id::text, t.kind, t.slug, t.name_ru, t.work_level, t.is_active,
		pt.status, COALESCE(pt.requested_by::text, ''), pt.evidence,
		COALESCE(pt.verified_by::text, ''), pt.verified_at, pt.rejection_reason, pt.created_at
	FROM auto_service_point_tags pt
	JOIN tags t ON t.id = pt.tag_id
`

func (s *Store) ListActiveRequestableTags(ctx context.Context, db querier, kind string) ([]TagSummary, error) {
	rows, err := db.Query(ctx, `
		SELECT id::text, kind, slug, name_ru, work_level, is_active
		FROM tags
		WHERE kind = $1 AND is_active
		ORDER BY name_ru, slug
	`, kind)
	if err != nil {
		return nil, fmt.Errorf("list service cabinet specialization tags: %w", err)
	}
	defer rows.Close()

	items := make([]TagSummary, 0)
	for rows.Next() {
		var item TagSummary
		if err := rows.Scan(&item.ID, &item.Kind, &item.Slug, &item.NameRU, &item.Level, &item.IsActive); err != nil {
			return nil, fmt.Errorf("scan service cabinet specialization tag: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service cabinet specialization tags: %w", err)
	}
	return items, nil
}

func (s *Store) RequireActiveMembership(ctx context.Context, db querier, pointID, userID string) error {
	var exists bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM auto_service_points s
			JOIN auto_service_point_memberships m ON m.auto_service_point_id = s.id
			WHERE s.id = $1::uuid AND m.user_id = $2::uuid AND m.status = 'active'
		)
	`, pointID, userID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check service point membership: %w", err)
	}
	if !exists {
		return echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	return nil
}

func (s *Store) ListPointTags(ctx context.Context, db querier, pointID string) ([]PointTag, error) {
	rows, err := db.Query(ctx, pointTagSelection+`
		WHERE pt.auto_service_point_id = $1::uuid
		ORDER BY pt.created_at, t.name_ru, t.id
	`, pointID)
	if err != nil {
		return nil, fmt.Errorf("list service point tag requests: %w", err)
	}
	defer rows.Close()

	items := make([]PointTag, 0)
	for rows.Next() {
		item, err := scanPointTag(rows)
		if err != nil {
			return nil, fmt.Errorf("scan service point tag request: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service point tag requests: %w", err)
	}
	return items, nil
}

func (s *Store) LockActiveRequestableTag(ctx context.Context, tx pgx.Tx, tagID string) error {
	var id string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM tags
		WHERE id = $1::uuid AND kind IN ('specialization', 'vehicle_make') AND is_active
		FOR UPDATE
	`, tagID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "Active specialization or vehicle make tag not found")
	}
	if err != nil {
		return fmt.Errorf("lock active specialization tag: %w", err)
	}
	return nil
}

func (s *Store) LockPointTagRequest(ctx context.Context, tx pgx.Tx, pointID, tagID string) (string, error) {
	var status string
	err := tx.QueryRow(ctx, `
		SELECT status FROM auto_service_point_tags
		WHERE auto_service_point_id = $1::uuid AND tag_id = $2::uuid
		FOR UPDATE
	`, pointID, tagID).Scan(&status)
	return status, err
}

func (s *Store) CreatePointTagRequest(
	ctx context.Context,
	tx pgx.Tx,
	pointID, tagID, userID string,
	evidence []byte,
) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO auto_service_point_tags (
			auto_service_point_id, tag_id, status, requested_by, evidence
		) VALUES ($1::uuid, $2::uuid, 'pending', $3::uuid, $4::jsonb)
	`, pointID, tagID, userID, evidence)
	return err
}

func (s *Store) ResubmitPointTagRequest(
	ctx context.Context,
	tx pgx.Tx,
	pointID, tagID, userID string,
	evidence []byte,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_point_tags SET status = 'pending', requested_by = $3::uuid,
			evidence = $4::jsonb, verified_by = NULL, verified_at = NULL,
			rejection_reason = '', created_at = now()
		WHERE auto_service_point_id = $1::uuid AND tag_id = $2::uuid
	`, pointID, tagID, userID, evidence)
	return err
}

func (s *Store) ListTagRequests(
	ctx context.Context,
	db querier,
	status string,
	limit int,
) ([]AdminTagRequest, int, error) {
	var total int
	if err := db.QueryRow(ctx, `
		SELECT count(*) FROM auto_service_point_tags WHERE status = $1
	`, status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count specialization tag requests: %w", err)
	}
	rows, err := db.Query(ctx, adminTagRequestSelection+`
		WHERE pt.status = $1
		ORDER BY pt.created_at, pt.auto_service_point_id, pt.tag_id
		LIMIT $2
	`, status, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("list moderation tag requests: %w", err)
	}
	defer rows.Close()

	items := make([]AdminTagRequest, 0, limit)
	for rows.Next() {
		item, err := scanAdminTagRequest(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan moderation tag request: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate moderation tag requests: %w", err)
	}
	return items, total, nil
}

func (s *Store) LockPointForTagDecision(ctx context.Context, tx pgx.Tx, pointID string) (bool, error) {
	var pointActive bool
	err := tx.QueryRow(ctx, `
		SELECT is_active FROM auto_service_points WHERE id = $1::uuid FOR UPDATE
	`, pointID).Scan(&pointActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, echo.NewHTTPError(http.StatusNotFound, "Tag request not found")
	}
	if err != nil {
		return false, fmt.Errorf("lock point for tag request decision: %w", err)
	}
	return pointActive, nil
}

func (s *Store) LockTagForDecision(ctx context.Context, tx pgx.Tx, tagID string) (bool, string, error) {
	var tagActive bool
	var tagKind string
	err := tx.QueryRow(ctx, `
		SELECT is_active, kind FROM tags WHERE id = $1::uuid FOR UPDATE
	`, tagID).Scan(&tagActive, &tagKind)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, "", echo.NewHTTPError(http.StatusNotFound, "Tag request not found")
	}
	if err != nil {
		return false, "", fmt.Errorf("lock tag for request decision: %w", err)
	}
	return tagActive, tagKind, nil
}

func (s *Store) LockTagRequestDecision(ctx context.Context, tx pgx.Tx, pointID, tagID string) (string, error) {
	var currentStatus string
	err := tx.QueryRow(ctx, `
		SELECT status FROM auto_service_point_tags
		WHERE auto_service_point_id = $1::uuid AND tag_id = $2::uuid FOR UPDATE
	`, pointID, tagID).Scan(&currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", echo.NewHTTPError(http.StatusNotFound, "Tag request not found")
	}
	if err != nil {
		return "", fmt.Errorf("lock tag request decision: %w", err)
	}
	return currentStatus, nil
}

func (s *Store) SaveTagRequestDecision(
	ctx context.Context,
	tx pgx.Tx,
	pointID, tagID, userID, decision, rejectionReason string,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_point_tags SET status = $3, verified_by = $4::uuid,
			verified_at = now(), rejection_reason = $5
		WHERE auto_service_point_id = $1::uuid AND tag_id = $2::uuid
	`, pointID, tagID, decision, userID, rejectionReason)
	return err
}

func (s *Store) LoadPointTag(ctx context.Context, db querier, pointID, tagID string) (PointTag, error) {
	item, err := scanPointTag(db.QueryRow(ctx, pointTagSelection+`
		WHERE pt.auto_service_point_id = $1::uuid AND pt.tag_id = $2::uuid
	`, pointID, tagID))
	if err != nil {
		return PointTag{}, fmt.Errorf("load service point tag request: %w", err)
	}
	return item, nil
}

func (s *Store) LoadAdminTagRequest(ctx context.Context, db querier, pointID, tagID string) (AdminTagRequest, error) {
	item, err := scanAdminTagRequest(db.QueryRow(ctx, adminTagRequestSelection+`
		WHERE pt.auto_service_point_id = $1::uuid AND pt.tag_id = $2::uuid
	`, pointID, tagID))
	if err != nil {
		return AdminTagRequest{}, fmt.Errorf("load moderation tag request: %w", err)
	}
	return item, nil
}

func requireActiveMembership(ctx context.Context, db querier, pointID, userID string) error {
	return NewStore().RequireActiveMembership(ctx, db, pointID, userID)
}

func lockActiveRequestableTag(ctx context.Context, tx pgx.Tx, tagID string) error {
	return NewStore().LockActiveRequestableTag(ctx, tx, tagID)
}

func loadPointTag(ctx context.Context, db querier, pointID, tagID string) (PointTag, error) {
	return NewStore().LoadPointTag(ctx, db, pointID, tagID)
}

func loadAdminTagRequest(ctx context.Context, db querier, pointID, tagID string) (AdminTagRequest, error) {
	return NewStore().LoadAdminTagRequest(ctx, db, pointID, tagID)
}

func scanPointTag(row rowScanner) (PointTag, error) {
	var item PointTag
	var requestedBy, verifiedBy string
	var evidence []byte
	err := row.Scan(
		&item.Tag.ID, &item.Tag.Kind, &item.Tag.Slug, &item.Tag.NameRU, &item.Tag.Level, &item.Tag.IsActive,
		&item.Status, &requestedBy, &evidence, &verifiedBy, &item.VerifiedAt,
		&item.RejectionReason, &item.CreatedAt,
	)
	if requestedBy != "" {
		item.RequestedBy = &requestedBy
	}
	if verifiedBy != "" {
		item.VerifiedBy = &verifiedBy
	}
	item.Evidence = json.RawMessage(evidence)
	return item, err
}

func scanAdminTagRequest(row rowScanner) (AdminTagRequest, error) {
	var item AdminTagRequest
	var requesterID, requesterPhone, requesterName, verifiedBy string
	var evidence []byte
	err := row.Scan(
		&item.Point.ID, &item.Point.Name, &item.Point.IsActive,
		&requesterID, &requesterPhone, &requesterName,
		&item.Tag.ID, &item.Tag.Kind, &item.Tag.Slug, &item.Tag.NameRU, &item.Tag.Level, &item.Tag.IsActive,
		&item.Status, &evidence, &verifiedBy, &item.VerifiedAt,
		&item.RejectionReason, &item.CreatedAt,
	)
	if requesterID != "" {
		item.Requester = &RequesterSummary{ID: requesterID, Phone: requesterPhone, DisplayName: requesterName}
	}
	if verifiedBy != "" {
		item.VerifiedBy = &verifiedBy
	}
	item.Evidence = json.RawMessage(evidence)
	return item, err
}
