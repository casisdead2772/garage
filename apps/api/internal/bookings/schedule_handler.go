package bookings

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/request"
)

func (h *Handler) GetBookingSchedule(c echo.Context) error {
	pointID := strings.TrimSpace(c.Param("id"))
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	response, err := h.service.GetBookingSchedule(c.Request().Context(), pointID)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, response)
}

func (h *Handler) PutBookingSchedule(c echo.Context) error {
	pointID := strings.TrimSpace(c.Param("id"))
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	var input localBookingScheduleInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.normalize(); err != nil {
		return asHTTPError(err)
	}

	response, err := h.service.PutBookingSchedule(c.Request().Context(), pointID, input)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, response)
}
