package bookings

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *Handler) GetDayBooking(c echo.Context) error {
	pointID, err := uuidParam(c, "point_id")
	if err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.GetDayBooking(c.Request().Context(), userID(c), pointID))
}

func (h *Handler) PutDayBooking(c echo.Context) error {
	pointID, err := uuidParam(c, "point_id")
	if err != nil {
		return err
	}
	var input dayBookingInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.PutDayBooking(c.Request().Context(), userID(c), pointID, input))
}

func (h *Handler) ExtendPointBooking(c echo.Context) error {
	target, err := readTarget(c, true)
	if err != nil {
		return err
	}
	var input extendBookingInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.ExtendPointBooking(c.Request().Context(), target.userID, target.pointID, target.id, input))
}
