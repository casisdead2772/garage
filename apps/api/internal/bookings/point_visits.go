package bookings

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/phonenumber"
)

// maxManualMinutes lets a service keep a whole day for itself.
const maxManualMinutes = minutesInDay

// createPointBookingInput is a visit that the service adds itself, usually
// after a call. An empty customer_name keeps the time without a customer.
type createPointBookingInput struct {
	ServiceID          string    `json:"service_id"`
	StartsAt           time.Time `json:"starts_at"`
	Date               string    `json:"date"`
	DurationMinutes    int       `json:"duration_minutes"`
	CustomerName       string    `json:"customer_name"`
	CustomerPhone      string    `json:"customer_phone"`
	VehicleDescription string    `json:"vehicle_description"`
	VehiclePlate       string    `json:"vehicle_plate"`
	Comment            string    `json:"comment"`
}

func (input *createPointBookingInput) normalize() error {
	for _, value := range []*string{
		&input.ServiceID, &input.CustomerName, &input.CustomerPhone, &input.VehicleDescription, &input.VehiclePlate, &input.Comment,
	} {
		*value = strings.TrimSpace(*value)
	}
	if input.ServiceID != "" && !uuidPattern.MatchString(input.ServiceID) {
		return badRequest("service_id must be a UUID or empty")
	}
	if input.Date != "" {
		if err := validateStartOrDate(input.StartsAt, input.Date); err != nil {
			return err
		}
	} else if input.StartsAt.IsZero() {
		return badRequest("starts_at or date is required")
	}
	if input.DurationMinutes < 0 || input.DurationMinutes > maxManualMinutes {
		return badRequest("duration_minutes must be between 0 and 1440")
	}
	if input.CustomerPhone != "" {
		phone, err := phonenumber.Normalize(input.CustomerPhone)
		if err != nil {
			return badRequest("customer_phone must use international E.164 format")
		}
		input.CustomerPhone = phone
	}
	if input.CustomerName == "" && (input.CustomerPhone != "" || input.VehicleDescription != "" || input.VehiclePlate != "" || input.Date != "") {
		return badRequest("customer_name is required for a visit")
	}
	if textLength(input.CustomerName) > 200 || textLength(input.VehicleDescription) > 500 ||
		textLength(input.VehiclePlate) > 32 || textLength(input.Comment) > 2000 {
		return badRequest("A text of the visit is too long")
	}
	return nil
}

func (h *Handler) CreatePointBooking(c echo.Context) error {
	pointID, err := uuidParam(c, "point_id")
	if err != nil {
		return err
	}
	var input createPointBookingInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusCreated)(h.service.CreatePointBooking(c.Request().Context(), userID(c), pointID, input))
}

// CreatePointBooking is not limited by the booking hours or by the number of
// places for a day: the service knows better what it can take. Only time that
// is already taken on every post is refused.
func (s *service) CreatePointBooking(ctx context.Context, userID, pointID string, input createPointBookingInput) (Booking, error) {
	return inTx(ctx, s.pool, "create service booking", func(tx pgx.Tx) (Booking, error) {
		if err := requirePointRole(ctx, tx, pointID, userID, bookingRoles); err != nil {
			return Booking{}, err
		}
		if err := lockBookingPoint(ctx, tx, pointID); err != nil {
			return Booking{}, err
		}
		place, err := placeManually(ctx, tx, pointID, input)
		if err != nil {
			return Booking{}, err
		}
		id, err := insertBooking(ctx, tx, createBookingInput{
			AutoServicePointID: pointID, ServiceID: input.ServiceID,
			createCustomerInput: createCustomerInput{
				CustomerName: input.CustomerName, CustomerPhone: input.CustomerPhone,
				VehicleDescription: input.VehicleDescription, VehiclePlate: input.VehiclePlate, Comment: input.Comment,
			},
		}, "", place)
		if err != nil {
			return Booking{}, err
		}
		booking, err := loadBooking(ctx, tx, id, pointScope(pointID), false)
		if err != nil {
			return Booking{}, err
		}
		return booking, recordBooking(ctx, tx, "", byService(userID), nil, booking)
	})
}

func placeManually(ctx context.Context, tx pgx.Tx, pointID string, input createPointBookingInput) (placement, error) {
	point, err := loadPointAvailability(ctx, tx, pointID)
	if err != nil {
		return placement{}, err
	}
	location, err := time.LoadLocation(point.timeZone)
	if err != nil {
		return placement{}, fmt.Errorf("load service time zone: %w", err)
	}
	now := time.Now()
	minutes, err := requestedMinutes(ctx, tx, pointID, input.ServiceID)
	if err != nil {
		return placement{}, err
	}
	if input.Date != "" {
		if input.Date < now.In(location).Format(time.DateOnly) {
			return placement{}, badRequest("date must not be in the past")
		}
		settings, err := loadDayBooking(ctx, tx, pointID)
		if err != nil {
			return placement{}, err
		}
		at := func(clock string) (time.Time, error) {
			return time.ParseInLocation(time.DateOnly+" 15:04", input.Date+" "+clock, location)
		}
		from, fromErr := at(settings.DropOffFrom)
		until, untilErr := at(settings.DropOffUntil)
		midnight, midnightErr := at("00:00")
		if err := errors.Join(fromErr, untilErr, midnightErr); err != nil {
			return placement{}, fmt.Errorf("read drop-off window: %w", err)
		}
		return placement{interval: interval{start: from, end: midnight.AddDate(0, 0, 1)}, dropOffUntil: &until}, nil
	}
	if input.DurationMinutes > 0 {
		minutes = input.DurationMinutes
	}
	if minutes == 0 {
		minutes = point.slotMinutes
	}
	visit := interval{start: input.StartsAt, end: input.StartsAt.Add(time.Duration(minutes) * time.Minute)}
	if !visit.end.After(now) {
		return placement{}, badRequest("The visit must not be in the past")
	}
	if _, err := ensureMainResource(ctx, tx, pointID); err != nil {
		return placement{}, err
	}
	resourceID, err := findFreeBookingRequestResource(ctx, tx, pointID, visit.start, visit.end)
	if errors.Is(err, pgx.ErrNoRows) {
		return placement{}, conflict("This time is already taken")
	}
	if err != nil {
		return placement{}, fmt.Errorf("find free post: %w", err)
	}
	return placement{interval: visit, resourceID: resourceID}, nil
}

type closeVisitInput struct {
	Version int `json:"version"`
}

func (input *closeVisitInput) normalize() error { return validateVersion(input.Version) }

// closePointVisit finishes a visit without a report or marks that the client did not come.
func (h *Handler) closePointVisit(record BookedRecord, target string) echo.HandlerFunc {
	return func(c echo.Context) error {
		item, err := readTarget(c, true)
		if err != nil {
			return err
		}
		var input closeVisitInput
		if err := readInput(c, &input); err != nil {
			return err
		}
		return respond(c, http.StatusOK)(h.service.ClosePointVisit(c.Request().Context(), item, record, target, input.Version))
	}
}

func (s *service) ClosePointVisit(ctx context.Context, item recordTarget, record BookedRecord, target string, version int) (any, error) {
	return inTx(ctx, s.pool, "close visit", func(tx pgx.Tx) (any, error) {
		if err := requirePointRole(ctx, tx, item.pointID, item.userID, bookingRoles); err != nil {
			return nil, err
		}
		load := func(forUpdate bool) (body any, current int, startsAt time.Time, zone string, err error) {
			if record == BookedByRequest {
				request, err := loadBookingRequest(ctx, tx, item.id, pointScope(item.pointID), forUpdate)
				return request, request.Version, request.currentTime().start, request.TimeZone, err
			}
			booking, err := loadBooking(ctx, tx, item.id, pointScope(item.pointID), forUpdate)
			return booking, booking.Version, booking.StartsAt, booking.TimeZone, err
		}
		_, current, startsAt, zone, err := load(true)
		if err != nil {
			return nil, err
		}
		if err := checkVersion(current, version); err != nil {
			return nil, err
		}
		location, err := time.LoadLocation(zone)
		if err != nil {
			return nil, fmt.Errorf("load service time zone: %w", err)
		}
		now := time.Now()
		if target == "no_show" && startsAt.After(now) {
			return nil, conflict("The visit has not started yet")
		}
		// A car may be ready before its time, but not on an earlier day.
		if startsAt.In(location).Format(time.DateOnly) > now.In(location).Format(time.DateOnly) {
			return nil, conflict("The day of the visit has not come yet")
		}
		if err := closeVisit(ctx, tx, record, item.id, item.userID, target); err != nil {
			return nil, err
		}
		body, _, _, _, err := load(false)
		return body, err
	})
}
