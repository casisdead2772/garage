package bookings

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
)

func (h *Handler) ListMyBookings(c echo.Context) error {
	principal := auth.PrincipalFromContext(c)
	if principal == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	items, err := h.service.ListMyBookings(c.Request().Context(), principal.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) ListMyRequests(c echo.Context) error {
	principal := auth.PrincipalFromContext(c)
	if principal == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	items, err := h.service.ListMyRequests(c.Request().Context(), principal.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}
