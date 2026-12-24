package catalog

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *Service
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{service: NewService(NewStore(pool))}
}

func (h *Handler) Register(e *echo.Echo) {
	e.GET("/api/v1/auto-service-points/:id", h.Get)
	e.GET("/api/v1/specialization-tags", h.ListSpecializationTags)
	e.GET("/api/v1/vehicle-makes", h.ListVehicleMakes)
}

func (h *Handler) Get(c echo.Context) error {
	id := strings.TrimSpace(c.Param("id"))
	if !isUUID(id) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}

	point, err := h.service.Get(c.Request().Context(), id)
	if errors.Is(err, errAutoServicePointNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, point)
}

func isUUID(value string) bool {
	compact := strings.ReplaceAll(value, "-", "")
	if len(compact) != 32 {
		return false
	}
	if _, err := strconv.ParseUint(compact[:16], 16, 64); err != nil {
		return false
	}
	_, err := strconv.ParseUint(compact[16:], 16, 64)
	return err == nil
}
