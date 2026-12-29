package bookings

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *Handler) GetBookingSchedule(c echo.Context) error {
	pointID, err := uuidParam(c, "point_id")
	if err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.GetBookingSchedule(c.Request().Context(), userID(c), pointID))
}

func (h *Handler) PutBookingSchedule(c echo.Context) error {
	pointID, err := uuidParam(c, "point_id")
	if err != nil {
		return err
	}
	var input localBookingScheduleInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.PutBookingSchedule(c.Request().Context(), userID(c), pointID, input))
}

func (h *Handler) DeleteBookingSchedule(c echo.Context) error {
	pointID, err := uuidParam(c, "point_id")
	if err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.DeleteBookingSchedule(c.Request().Context(), userID(c), pointID))
}
