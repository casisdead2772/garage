package bookings

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/request"
)

func (h *Handler) CreateBooking(c echo.Context) error {
	var input createBookingInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.normalize(); err != nil {
		return asHTTPError(err)
	}

	booking, err := h.service.CreateBooking(c.Request().Context(), input)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusCreated, booking)
}

func (h *Handler) ListBookings(c echo.Context) error {
	pointID := strings.TrimSpace(c.QueryParam("point_id"))
	if pointID != "" && !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "point_id must be a UUID")
	}
	items, err := h.service.ListBookings(c.Request().Context(), pointID)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) CancelBooking(c echo.Context) error {
	id := strings.TrimSpace(c.Param("id"))
	if !uuidPattern.MatchString(id) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	var input struct {
		Reason string `json:"reason"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Reason == "" || textLength(input.Reason) > 2000 {
		return echo.NewHTTPError(http.StatusBadRequest, "reason must contain between 1 and 2000 characters")
	}

	booking, err := h.service.CancelBooking(c.Request().Context(), id, input.Reason)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, booking)
}
