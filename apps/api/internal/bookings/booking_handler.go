package bookings

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *Handler) CreateBooking(c echo.Context) error {
	var input createBookingInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusCreated)(h.service.CreateBooking(c.Request().Context(), userID(c), input))
}

func (h *Handler) ListMyBookings(c echo.Context) error {
	items, err := h.service.ListClientBookings(c.Request().Context(), userID(c))
	return respondList(c, items, err)
}

func (h *Handler) ListMoveSlots(c echo.Context) error {
	target, err := readTarget(c, false)
	if err != nil {
		return err
	}
	query, err := parseSlotQuery(c)
	if err != nil {
		return asHTTPError(err)
	}
	return respond(c, http.StatusOK)(h.service.ListMoveSlots(c.Request().Context(), target.userID, target.id, query))
}

func (h *Handler) MoveMyBooking(c echo.Context) error {
	target, err := readTarget(c, false)
	if err != nil {
		return err
	}
	var input moveBookingInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.MoveClientBooking(c.Request().Context(), target.userID, target.id, input))
}

func (h *Handler) CancelMyBooking(c echo.Context) error {
	target, err := readTarget(c, false)
	if err != nil {
		return err
	}
	var input cancelBookingInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.CancelClientBooking(c.Request().Context(), target.userID, target.id, input))
}

func (h *Handler) ListPointBookings(c echo.Context) error {
	pointID, err := uuidParam(c, "point_id")
	if err != nil {
		return err
	}
	items, err := h.service.ListPointBookings(c.Request().Context(), userID(c), pointID)
	return respondList(c, items, err)
}

func (h *Handler) CancelPointBooking(c echo.Context) error {
	target, err := readTarget(c, true)
	if err != nil {
		return err
	}
	var input cancelBookingInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	// The client is told why; their own cancellation needs no explanation.
	if input.Reason == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "reason is required")
	}
	return respond(c, http.StatusOK)(h.service.CancelPointBooking(c.Request().Context(), target.userID, target.pointID, target.id, input))
}
