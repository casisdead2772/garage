package bookings

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *service
}

func NewHandler(pool *pgxpool.Pool, currency string) *Handler {
	return &Handler{service: newService(pool, currency)}
}

// Register keeps the local skeleton endpoints public and protects only customer history.
func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.GET("/api/v1/my/bookings", h.ListMyBookings, requireAuth)
	e.GET("/api/v1/my/booking-requests", h.ListMyRequests, requireAuth)
	e.GET("/api/v1/auto-service-points/:id/slots", h.ListSlots)
	e.GET("/api/v1/local/service-points/:id/booking-schedule", h.GetBookingSchedule)
	e.PUT("/api/v1/local/service-points/:id/booking-schedule", h.PutBookingSchedule)
	e.POST("/api/v1/bookings", h.CreateBooking)
	e.POST("/api/v1/booking-requests", h.CreateRequest)
	e.GET("/api/v1/local/bookings", h.ListBookings)
	e.GET("/api/v1/local/booking-requests", h.ListRequests)
	e.POST("/api/v1/bookings/:id/cancel", h.CancelBooking)
	e.POST("/api/v1/booking-requests/:id/confirm", h.ConfirmRequest)
	e.POST("/api/v1/booking-requests/:id/reject", h.RejectRequest)
	e.POST("/api/v1/booking-requests/:id/propose-time", h.ProposeRequestTime)
	e.POST("/api/v1/booking-requests/:id/cancel", h.CancelRequest)
}

func (h *Handler) ListSlots(c echo.Context) error {
	pointID := strings.TrimSpace(c.Param("id"))
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	from := time.Now()
	if raw := strings.TrimSpace(c.QueryParam("from")); raw != "" {
		value, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "from must be an RFC 3339 timestamp")
		}
		from = value
	}
	var to *time.Time
	if raw := strings.TrimSpace(c.QueryParam("to")); raw != "" {
		value, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "to must be an RFC 3339 timestamp")
		}
		if !value.After(from) {
			return echo.NewHTTPError(http.StatusBadRequest, "to must be later than from")
		}
		to = &value
	}
	limit := 100
	if raw := strings.TrimSpace(c.QueryParam("limit")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 200 {
			return echo.NewHTTPError(http.StatusBadRequest, "limit must be an integer between 1 and 200")
		}
		limit = value
	}

	response, err := h.service.ListSlots(c.Request().Context(), pointID, from, to, limit)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, response)
}

func asHTTPError(err error) error {
	var applicationErr *applicationError
	if !errors.As(err, &applicationErr) {
		return err
	}
	switch applicationErr.kind {
	case applicationBadRequest:
		return echo.NewHTTPError(http.StatusBadRequest, applicationErr.message)
	case applicationNotFound:
		return echo.NewHTTPError(http.StatusNotFound, applicationErr.message)
	case applicationConflict:
		return echo.NewHTTPError(http.StatusConflict, applicationErr.message)
	default:
		return err
	}
}
