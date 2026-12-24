package bookings

import "github.com/labstack/echo/v4"

func (h *Handler) ListMyBookingHistory(c echo.Context) error {
	return h.listHistory(c, BookedByBooking, false)
}

func (h *Handler) ListMyRequestHistory(c echo.Context) error {
	return h.listHistory(c, BookedByRequest, false)
}

func (h *Handler) ListPointBookingHistory(c echo.Context) error {
	return h.listHistory(c, BookedByBooking, true)
}

func (h *Handler) ListPointRequestHistory(c echo.Context) error {
	return h.listHistory(c, BookedByRequest, true)
}

func (h *Handler) listHistory(c echo.Context, record BookedRecord, forPoint bool) error {
	target, err := readTarget(c, forPoint)
	if err != nil {
		return err
	}
	var items []HistoryEntry
	if forPoint {
		items, err = h.service.ListPointHistory(c.Request().Context(), target.userID, target.pointID, record, target.id)
	} else {
		items, err = h.service.ListClientHistory(c.Request().Context(), target.userID, record, target.id)
	}
	return respondList(c, items, err)
}
