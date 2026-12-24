package bookings

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	maxNearestPoints  = 50
	maxNearestMinutes = 24 * 60
)

type NearestSlot struct {
	AutoServicePointID string    `json:"auto_service_point_id"`
	StartsAt           time.Time `json:"starts_at"`
	EndsAt             time.Time `json:"ends_at"`
	TimeZone           string    `json:"time_zone"`
}

// NearestSlots returns the first free start time of each service, in the order
// of the IDs. Services without free time or without online booking by time are
// left out. Zero minutes mean one slot. It only reads.
func NearestSlots(ctx context.Context, db dbQuerier, pointIDs []string, minutes int) ([]NearestSlot, error) {
	points, err := loadAvailability(ctx, db, pointIDs)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	items := make([]NearestSlot, 0, len(points))
	for _, id := range pointIDs {
		id = strings.ToLower(id)
		point := points[id]
		if point == nil {
			continue
		}
		delete(points, id) // A repeated ID is answered once.
		for _, slot := range point.freeSlots(slotSearch{now: now, from: now, limit: 1, minutes: minutes}) {
			items = append(items, NearestSlot{
				AutoServicePointID: id, StartsAt: slot.StartsAt, EndsAt: slot.EndsAt, TimeZone: point.timeZone,
			})
		}
	}
	return items, nil
}

func (h *Handler) ListNearestSlots(c echo.Context) error {
	ids := strings.Split(c.QueryParam("ids"), ",")
	if len(ids) > maxNearestPoints {
		return echo.NewHTTPError(http.StatusBadRequest, "ids must contain at most 50 UUIDs")
	}
	for _, id := range ids {
		if !uuidPattern.MatchString(id) {
			return echo.NewHTTPError(http.StatusBadRequest, "ids must be a comma-separated list of UUIDs")
		}
	}
	minutes := 0
	if raw := c.QueryParam("duration_minutes"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > maxNearestMinutes {
			return echo.NewHTTPError(http.StatusBadRequest, "duration_minutes must be an integer between 1 and 1440")
		}
		minutes = value
	}
	items, err := NearestSlots(c.Request().Context(), h.service.pool, ids, minutes)
	return respondList(c, items, err)
}
