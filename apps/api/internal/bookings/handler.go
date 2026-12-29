package bookings

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

type Handler struct {
	service *service
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{service: newService(pool)}
}

// Register leaves only free slots public. Under /my a client acts on their own
// records; under /service every call checks membership of the service point.
func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.GET("/api/v1/auto-service-points/nearest-slots", h.ListNearestSlots)
	e.GET("/api/v1/auto-service-points/:id/slots", h.ListSlots)

	e.POST("/api/v1/bookings", h.CreateBooking, requireAuth)
	e.POST("/api/v1/booking-requests", h.CreateRequest, requireAuth)

	my := e.Group("/api/v1/my", requireAuth)
	my.GET("/bookings", h.ListMyBookings)
	my.GET("/bookings/:id/slots", h.ListMoveSlots)
	my.POST("/bookings/:id/move", h.MoveMyBooking)
	my.POST("/bookings/:id/cancel", h.CancelMyBooking)
	my.GET("/bookings/:id/history", h.ListMyBookingHistory)
	my.GET("/booking-requests", h.ListMyRequests)
	my.GET("/booking-requests/:id/history", h.ListMyRequestHistory)
	my.POST("/booking-requests/:id/accept", h.AcceptMyRequest)
	my.POST("/booking-requests/:id/move", h.MoveMyRequest)
	my.POST("/booking-requests/:id/cancel", h.CancelMyRequest)

	point := e.Group("/api/v1/service/points/:point_id", requireAuth)
	point.GET("/bookings", h.ListPointBookings)
	point.POST("/bookings", h.CreatePointBooking)
	point.POST("/bookings/:id/cancel", h.CancelPointBooking)
	point.POST("/bookings/:id/complete", h.closePointVisit(BookedByBooking, "completed"))
	point.POST("/bookings/:id/no-show", h.closePointVisit(BookedByBooking, "no_show"))
	point.POST("/booking-requests/:id/complete", h.closePointVisit(BookedByRequest, "completed"))
	point.POST("/booking-requests/:id/no-show", h.closePointVisit(BookedByRequest, "no_show"))
	point.GET("/booking-requests", h.ListPointRequests)
	point.POST("/booking-requests/:id/confirm", h.ConfirmRequest)
	point.POST("/booking-requests/:id/reject", h.RejectRequest)
	point.POST("/booking-requests/:id/propose-time", h.ProposeRequestTime)
	point.POST("/booking-requests/:id/cancel", h.CancelPointRequest)
	point.GET("/booking-schedule", h.GetBookingSchedule)
	point.PUT("/booking-schedule", h.PutBookingSchedule)
	point.DELETE("/booking-schedule", h.DeleteBookingSchedule)
	point.GET("/day-booking", h.GetDayBooking)
	point.PUT("/day-booking", h.PutDayBooking)
	point.POST("/bookings/:id/days", h.ExtendPointBooking)
	point.GET("/bookings/:id/history", h.ListPointBookingHistory)
	point.GET("/booking-requests/:id/history", h.ListPointRequestHistory)
}

func (h *Handler) ListSlots(c echo.Context) error {
	pointID, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	query, err := parseSlotQuery(c)
	if err != nil {
		return asHTTPError(err)
	}
	return respond(c, http.StatusOK)(h.service.ListSlots(c.Request().Context(), pointID, query))
}

func parseSlotQuery(c echo.Context) (slotQuery, error) {
	query := slotQuery{from: time.Now(), limit: 100, serviceID: strings.TrimSpace(c.QueryParam("service_id"))}
	if query.serviceID != "" && !uuidPattern.MatchString(query.serviceID) {
		return slotQuery{}, badRequest("service_id must be a UUID")
	}
	if raw := strings.TrimSpace(c.QueryParam("from")); raw != "" {
		value, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return slotQuery{}, badRequest("from must be an RFC 3339 timestamp")
		}
		query.from = value
	}
	if raw := strings.TrimSpace(c.QueryParam("to")); raw != "" {
		value, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return slotQuery{}, badRequest("to must be an RFC 3339 timestamp")
		}
		if !value.After(query.from) {
			return slotQuery{}, badRequest("to must be later than from")
		}
		query.to = &value
	}
	if raw := strings.TrimSpace(c.QueryParam("limit")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 200 {
			return slotQuery{}, badRequest("limit must be an integer between 1 and 200")
		}
		query.limit = value
	}
	return query, nil
}

func uuidParam(c echo.Context, name string) (string, error) {
	value := strings.TrimSpace(c.Param(name))
	if !uuidPattern.MatchString(value) {
		return "", echo.NewHTTPError(http.StatusBadRequest, name+" must be a UUID")
	}
	return value, nil
}

// recordTarget is one booking or request, addressed by the signed-in user.
type recordTarget struct {
	userID  string
	pointID string // empty on the client side
	id      string
}

func readTarget(c echo.Context, forPoint bool) (recordTarget, error) {
	target := recordTarget{userID: userID(c)}
	var err error
	if forPoint {
		if target.pointID, err = uuidParam(c, "point_id"); err != nil {
			return recordTarget{}, err
		}
	}
	target.id, err = uuidParam(c, "id")
	return target, err
}

// userID is safe because every caller is registered behind requireAuth.
func userID(c echo.Context) string {
	return auth.PrincipalFromContext(c).UserID
}

// readInput decodes the body and runs the checks of the input itself.
func readInput(c echo.Context, input interface{ normalize() error }) error {
	if err := request.JSON(c, input); err != nil {
		return err
	}
	return asHTTPError(input.normalize())
}

func respond(c echo.Context, status int) func(any, error) error {
	return func(body any, err error) error {
		if err != nil {
			return asHTTPError(err)
		}
		return c.JSON(status, body)
	}
}

func respondList[T any](c echo.Context, items []T, err error) error {
	return respond(c, http.StatusOK)(map[string]any{"items": items}, err)
}

func asHTTPError(err error) error {
	var applicationErr *applicationError
	if !errors.As(err, &applicationErr) {
		return err
	}
	switch applicationErr.kind {
	case applicationBadRequest:
		return echo.NewHTTPError(http.StatusBadRequest, applicationErr.message)
	case applicationForbidden:
		return echo.NewHTTPError(http.StatusForbidden, applicationErr.message)
	case applicationNotFound:
		return echo.NewHTTPError(http.StatusNotFound, applicationErr.message)
	case applicationConflict:
		return echo.NewHTTPError(http.StatusConflict, applicationErr.message)
	default:
		return err
	}
}
