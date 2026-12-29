package serviceprofile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

const maxTagChanges = 300

// adminTagComment is the evidence of a tag that nobody requested.
const adminTagComment = "Добавлено администратором без заявки"

// AdminPoint adds what only administrators see. Sources are read-only, and
// ownership changes only through claims, appeals and the access page.
type AdminPoint struct {
	Point
	Sources     []PointSource `json:"sources"`
	Members     []PointMember `json:"members"`
	OpenAppeals int           `json:"open_appeals"`
}

type PointSource struct {
	Source      string    `json:"source"`
	ExternalID  string    `json:"external_id"`
	URL         string    `json:"url"`
	Attribution string    `json:"attribution"`
	License     string    `json:"license"`
	Status      string    `json:"status"`
	RetrievedAt time.Time `json:"retrieved_at"`
}

type PointMember struct {
	Phone       string    `json:"phone"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
}

// AdminGetPoint also returns hidden cards, which the public catalog does not.
func (h *Handler) AdminGetPoint(c echo.Context) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	ctx := c.Request().Context()
	point, err := h.service().store.LoadAdminPoint(ctx, h.pool, pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return err
	}
	result := AdminPoint{Point: point}

	rows, err := h.pool.Query(ctx, `
		SELECT source, external_id, source_url, source_attribution, source_license, status, retrieved_at
		FROM auto_service_point_sources WHERE auto_service_point_id = $1::uuid ORDER BY retrieved_at, source
	`, pointID)
	if err != nil {
		return fmt.Errorf("list service point sources: %w", err)
	}
	if result.Sources, err = pgx.CollectRows(rows, pgx.RowToStructByPos[PointSource]); err != nil {
		return fmt.Errorf("scan service point sources: %w", err)
	}
	rows, err = h.pool.Query(ctx, `
		SELECT u.phone, COALESCE(u.display_name, ''), m.role, m.created_at
		FROM auto_service_point_memberships m
		JOIN users u ON u.id = m.user_id
		WHERE m.auto_service_point_id = $1::uuid AND m.status = 'active'
		ORDER BY array_position(ARRAY['owner', 'manager', 'staff'], m.role), m.created_at
	`, pointID)
	if err != nil {
		return fmt.Errorf("list service point members: %w", err)
	}
	if result.Members, err = pgx.CollectRows(rows, pgx.RowToStructByPos[PointMember]); err != nil {
		return fmt.Errorf("scan service point members: %w", err)
	}
	if err := h.pool.QueryRow(ctx, `
		SELECT count(*) FROM ownership_appeals
		WHERE auto_service_point_id = $1::uuid AND status IN ('sent', 'under_review')
	`, pointID).Scan(&result.OpenAppeals); err != nil {
		return fmt.Errorf("count service point appeals: %w", err)
	}
	return c.JSON(http.StatusOK, result)
}

func (h *Handler) AdminRemovePointPhoto(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	var input struct {
		UpdatedAt string `json:"updated_at"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	expectedUpdatedAt, err := parseExpectedUpdatedAt(input.UpdatedAt)
	if err != nil {
		return err
	}
	point, err := h.service().AdminRemovePhoto(c.Request().Context(), c.Param("id"), expectedUpdatedAt)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, point)
}

func (h *Handler) AdminListPointTags(c echo.Context) error { return h.adminPointTags(c, nil, nil) }

// AdminChangePointTags adds and removes works and makes. Sending only the
// difference keeps changes that somebody else made in the meantime.
func (h *Handler) AdminChangePointTags(c echo.Context) error {
	var input struct {
		Add    []string `json:"add"`
		Remove []string `json:"remove"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if count := len(input.Add) + len(input.Remove); count == 0 || count > maxTagChanges {
		return echo.NewHTTPError(http.StatusBadRequest, "Send between 1 and 300 tags to add or remove")
	}
	for _, ids := range [][]string{input.Add, input.Remove} {
		for i, id := range ids {
			if !uuidPattern.MatchString(id) {
				return echo.NewHTTPError(http.StatusBadRequest, "Invalid tag id")
			}
			ids[i] = strings.ToLower(id)
		}
		// One order of locks for all administrators.
		slices.Sort(ids)
	}
	for _, id := range input.Add {
		if slices.Contains(input.Remove, id) {
			return echo.NewHTTPError(http.StatusBadRequest, "A tag cannot be added and removed at once")
		}
	}
	return h.adminPointTags(c, input.Add, input.Remove)
}

func (h *Handler) adminPointTags(c echo.Context, add, remove []string) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	ctx, store := c.Request().Context(), h.service().store
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin admin tag change: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := store.LockAdminPoint(ctx, tx, pointID); errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	} else if err != nil {
		return fmt.Errorf("lock service point tags: %w", err)
	}
	adminID := auth.PrincipalFromContext(c).UserID
	for _, tagID := range add {
		if err := store.LockActiveRequestableTag(ctx, tx, tagID); err != nil {
			return err
		}
		if err := store.VerifyTagByAdmin(ctx, tx, pointID, tagID, adminID); err != nil {
			return err
		}
	}
	// Requests waiting for a decision stay in the moderation queue.
	if _, err := tx.Exec(ctx, `
		DELETE FROM auto_service_point_tags
		WHERE auto_service_point_id = $1::uuid AND tag_id = ANY($2::uuid[]) AND status <> 'pending'
	`, pointID, remove); err != nil {
		return fmt.Errorf("remove service point tags: %w", err)
	}
	items, err := store.ListPointTags(ctx, tx, pointID)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit admin tag change: %w", err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

// VerifyTagByAdmin adds a verified tag. An existing request keeps its requester
// and evidence and is resolved; an already verified tag keeps its verifier.
func (s *Store) VerifyTagByAdmin(ctx context.Context, tx pgx.Tx, pointID, tagID, adminID string) error {
	evidence, err := json.Marshal(map[string]string{"source": "admin", "comment": adminTagComment})
	if err != nil {
		return fmt.Errorf("encode admin tag evidence: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO auto_service_point_tags AS current (
			auto_service_point_id, tag_id, status, requested_by, evidence, verified_by, verified_at
		) VALUES ($1::uuid, $2::uuid, 'verified', $3::uuid, $4::jsonb, $3::uuid, now())
		ON CONFLICT (auto_service_point_id, tag_id) DO UPDATE SET
			status = 'verified', verified_by = EXCLUDED.verified_by, verified_at = now(), rejection_reason = ''
		WHERE current.status <> 'verified'
	`, pointID, tagID, adminID, evidence); err != nil {
		return fmt.Errorf("verify service point tag: %w", err)
	}
	return nil
}
