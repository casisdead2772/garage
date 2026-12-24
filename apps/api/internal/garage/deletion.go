package garage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
)

// restoreWindow is how long a deleted item can be brought back. After it the
// cleanup removes the item and its files for good.
const restoreWindow = 7 * 24 * time.Hour

// deletable is a kind of garage item. Its table has id, vehicle_id and deleted_at.
type deletable struct {
	kind  string
	table string
	// title is an SQL expression over the row x.
	title string
}

var (
	deletableVehicle  = deletable{kind: "vehicle", table: "garage_vehicles", title: "x.make || ' ' || x.model"}
	deletableEntry    = deletable{kind: "entry", table: "garage_maintenance_entries", title: "x.title"}
	deletableFuel     = deletable{kind: "fuel_entry", table: "garage_fuel_entries", title: "x.fueled_on::text"}
	deletableReminder = deletable{kind: "reminder", table: "garage_maintenance_reminders", title: "x.title"}
	deletableDocument = deletable{kind: "document", table: "garage_documents", title: "COALESCE(NULLIF(x.title, ''), x.kind)"}
	deletableFile     = deletable{kind: "file", table: "garage_files", title: "x.name"}
	deletables        = []deletable{deletableVehicle, deletableEntry, deletableFuel, deletableReminder, deletableDocument, deletableFile}
)

// owned limits the row x to the user in the parameter. Things of a deleted
// vehicle come back only together with it.
func (item deletable) owned(parameter string) string {
	if item == deletableVehicle {
		return "x.user_id = " + parameter + "::uuid"
	}
	return "EXISTS (SELECT 1 FROM garage_vehicles v WHERE v.id = x.vehicle_id AND v.user_id = " + parameter + "::uuid AND v.deleted_at IS NULL)"
}

type deletionService struct {
	pool *pgxpool.Pool
}

type DeletedItem struct {
	Kind         string    `json:"kind"`
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	DeletedAt    time.Time `json:"deleted_at"`
	RestoreUntil time.Time `json:"restore_until"`
}

func (h *Handler) Delete(item deletable) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !uuidPattern.MatchString(c.Param("id")) {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid id")
		}
		deletedAt, err := h.deletion.delete(c.Request().Context(), auth.PrincipalFromContext(c).UserID, item, c.Param("id"))
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, map[string]any{"id": c.Param("id"), "restore_until": deletedAt.Add(restoreWindow)})
	}
}

func (h *Handler) Restore(item deletable) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !uuidPattern.MatchString(c.Param("id")) {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid id")
		}
		if err := h.deletion.restore(c.Request().Context(), auth.PrincipalFromContext(c).UserID, item, c.Param("id")); err != nil {
			return err
		}
		return c.NoContent(http.StatusNoContent)
	}
}

func (h *Handler) ListDeleted(c echo.Context) error {
	items, err := h.deletion.list(c.Request().Context(), auth.PrincipalFromContext(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (s deletionService) delete(ctx context.Context, userID string, item deletable, id string) (time.Time, error) {
	var deletedAt time.Time
	err := s.pool.QueryRow(ctx, `
		UPDATE `+item.table+` x SET deleted_at = now()
		WHERE x.id = $1::uuid AND x.deleted_at IS NULL AND `+item.owned("$2")+`
		RETURNING x.deleted_at
	`, id, userID).Scan(&deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, echo.NewHTTPError(http.StatusNotFound, "Nothing to delete")
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("delete garage %s: %w", item.kind, err)
	}
	return deletedAt, nil
}

func (s deletionService) restore(ctx context.Context, userID string, item deletable, id string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE `+item.table+` x SET deleted_at = NULL
		WHERE x.id = $1::uuid AND x.deleted_at > now() - $3::interval AND `+item.owned("$2"),
		id, userID, restoreWindow)
	if err != nil {
		return fmt.Errorf("restore garage %s: %w", item.kind, err)
	}
	if tag.RowsAffected() == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "Nothing to restore")
	}
	return nil
}

func (s deletionService) list(ctx context.Context, userID string) ([]DeletedItem, error) {
	parts := make([]string, 0, len(deletables))
	for _, item := range deletables {
		parts = append(parts, `SELECT '`+item.kind+`', x.id::text, `+item.title+`, x.deleted_at
			FROM `+item.table+` x WHERE x.deleted_at > now() - $1::interval AND `+item.owned("$2"))
	}
	rows, err := s.pool.Query(ctx, strings.Join(parts, " UNION ALL ")+" ORDER BY 4 DESC, 2 LIMIT 100", restoreWindow, userID)
	if err != nil {
		return nil, fmt.Errorf("list deleted garage items: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (DeletedItem, error) {
		var item DeletedItem
		err := row.Scan(&item.Kind, &item.ID, &item.Title, &item.DeletedAt)
		item.RestoreUntil = item.DeletedAt.Add(restoreWindow)
		return item, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan deleted garage items: %w", err)
	}
	return items, nil
}
