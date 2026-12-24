package favorites

import (
	"context"
	"errors"
	"net/http"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
)

var pointIDPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type store interface {
	List(ctx context.Context, userID string) ([]string, error)
	Add(ctx context.Context, userID, pointID string) error
	Remove(ctx context.Context, userID, pointID string) error
}

type Handler struct {
	store store
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{store: newPostgresStore(pool)}
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.GET("/api/v1/favorites", h.List, requireAuth)
	e.PUT("/api/v1/favorites/:point_id", h.Add, requireAuth)
	e.DELETE("/api/v1/favorites/:point_id", h.Remove, requireAuth)
}

func (h *Handler) List(c echo.Context) error {
	principal := auth.PrincipalFromContext(c)
	if principal == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	items, err := h.store.List(c.Request().Context(), principal.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, struct {
		Items []string `json:"items"`
	}{Items: items})
}

func (h *Handler) Add(c echo.Context) error {
	pointID, err := requestPointID(c)
	if err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	if principal == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	if err := h.store.Add(c.Request().Context(), principal.UserID, pointID); errors.Is(err, errServicePointNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	} else if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) Remove(c echo.Context) error {
	pointID, err := requestPointID(c)
	if err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	if principal == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	if err := h.store.Remove(c.Request().Context(), principal.UserID, pointID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func requestPointID(c echo.Context) (string, error) {
	pointID := c.Param("point_id")
	if !pointIDPattern.MatchString(pointID) {
		return "", echo.NewHTTPError(http.StatusBadRequest, "point_id must be a UUID")
	}
	return pointID, nil
}
