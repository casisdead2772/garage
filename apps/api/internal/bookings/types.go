package bookings

import (
	"regexp"
	"time"

	"pasat/apps/api/internal/serviceoffers"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Service struct {
	ID              string              `json:"id"`
	Work            *serviceoffers.Work `json:"work"`
	Name            string              `json:"name"`
	Description     string              `json:"description"`
	DurationMinutes int                 `json:"duration_minutes"`
	PriceKind       string              `json:"price_kind"`
	PriceMinor      *int64              `json:"price_minor"`
	PriceToMinor    *int64              `json:"price_to_minor"`
	Currency        string              `json:"currency"`
	PriceIncludes   string              `json:"price_includes"`
	PriceConditions string              `json:"price_conditions"`
}

type Slot struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

// Day is a free day of a service that takes cars by day.
type Day struct {
	Date         string    `json:"date"` // YYYY-MM-DD in the zone of the service
	StartsAt     time.Time `json:"starts_at"`
	DropOffUntil time.Time `json:"drop_off_until"`
	PlacesLeft   int       `json:"places_left"`
}

// Kinds of a booking.
const (
	KindTime = "time"
	KindDay  = "day"
)

type SlotsResponse struct {
	Items    []Slot    `json:"items"`
	Services []Service `json:"services"`
	// Days on which the car can be left without choosing an hour.
	Days     []Day  `json:"days"`
	TimeZone string `json:"time_zone"`
	// SlotDurationMinutes is the usual length of a visit without an offer.
	SlotDurationMinutes int `json:"slot_duration_minutes"`
}

// servicePoint is what both sides need to show the visit without other requests.
type servicePoint struct {
	ServiceName           string  `json:"service_name"`
	ServicePointName      string  `json:"service_point_name"`
	TimeZone              string  `json:"time_zone"`
	ServicePointPhone     string  `json:"service_point_phone"`
	ServicePointAddress   string  `json:"service_point_address"`
	ServicePointLatitude  float64 `json:"service_point_latitude"`
	ServicePointLongitude float64 `json:"service_point_longitude"`
}

// Booking of kind "day" has no resource: the car is left between StartsAt and
// DropOffUntil, and EndsAt is the midnight after the day when it should be ready.
type Booking struct {
	ID                 string     `json:"id"`
	Kind               string     `json:"kind"`
	DropOffUntil       *time.Time `json:"drop_off_until"`
	AutoServicePointID string     `json:"auto_service_point_id"`
	BookingResourceID  string     `json:"booking_resource_id"`
	ServiceID          string     `json:"service_id"`
	ClientID           string     `json:"client_id"`
	CustomerName       string     `json:"customer_name"`
	CustomerPhone      string     `json:"customer_phone"`
	GarageVehicleID    *string    `json:"garage_vehicle_id"`
	VehicleDescription string     `json:"vehicle_description"`
	VehiclePlate       string     `json:"vehicle_plate"`
	Comment            string     `json:"comment"`
	StartsAt           time.Time  `json:"starts_at"`
	EndsAt             time.Time  `json:"ends_at"`
	Status             string     `json:"status"`
	CancellationReason string     `json:"cancellation_reason"`
	CancelledAt        *time.Time `json:"cancelled_at"`
	Version            int        `json:"version"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	servicePoint
}

type BookingRequest struct {
	ID                 string     `json:"id"`
	AutoServicePointID string     `json:"auto_service_point_id"`
	BookingResourceID  string     `json:"booking_resource_id"`
	ServiceID          string     `json:"service_id"`
	ClientID           string     `json:"client_id"`
	CustomerName       string     `json:"customer_name"`
	CustomerPhone      string     `json:"customer_phone"`
	GarageVehicleID    *string    `json:"garage_vehicle_id"`
	VehicleDescription string     `json:"vehicle_description"`
	VehiclePlate       string     `json:"vehicle_plate"`
	Comment            string     `json:"comment"`
	DesiredStartsAt    time.Time  `json:"desired_starts_at"`
	DesiredEndsAt      time.Time  `json:"desired_ends_at"`
	ProposedStartsAt   *time.Time `json:"proposed_starts_at"`
	ProposedEndsAt     *time.Time `json:"proposed_ends_at"`
	AgreedStartsAt     *time.Time `json:"agreed_starts_at"`
	AgreedEndsAt       *time.Time `json:"agreed_ends_at"`
	Status             string     `json:"status"`
	DecisionComment    string     `json:"decision_comment"`
	Version            int        `json:"version"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	servicePoint
}

type createCustomerInput struct {
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
	// GarageVehicleID links the visit to the garage. The description and the
	// plate are a copy that the client may edit for this booking only.
	GarageVehicleID    *string `json:"garage_vehicle_id"`
	VehicleDescription string  `json:"vehicle_description"`
	VehiclePlate       string  `json:"vehicle_plate"`
	Comment            string  `json:"comment"`
}

// ServiceID is empty when the client describes another work in the comment.
// StartsAt books time and Date a whole day; exactly one of them is given.
type createBookingInput struct {
	AutoServicePointID string    `json:"auto_service_point_id"`
	ServiceID          string    `json:"service_id"`
	StartsAt           time.Time `json:"starts_at"`
	Date               string    `json:"date"`
	createCustomerInput
}

type createRequestInput struct {
	AutoServicePointID string    `json:"auto_service_point_id"`
	ServiceID          string    `json:"service_id"`
	DesiredStartsAt    time.Time `json:"desired_starts_at"`
	DesiredEndsAt      time.Time `json:"desired_ends_at"`
	createCustomerInput
}

// Every change names the version it was decided on.
type cancelBookingInput struct {
	Version int    `json:"version"`
	Reason  string `json:"reason"`
}

type moveBookingInput struct {
	Version  int       `json:"version"`
	StartsAt time.Time `json:"starts_at"`
	Date     string    `json:"date"`
}

type extendBookingInput struct {
	Version int `json:"version"`
	// LastDay is the date on which the car should be ready.
	LastDay string `json:"last_day"`
}

type acceptRequestInput struct {
	Version int `json:"version"`
}

type moveRequestInput struct {
	Version         int       `json:"version"`
	DesiredStartsAt time.Time `json:"desired_starts_at"`
	DesiredEndsAt   time.Time `json:"desired_ends_at"`
}

type confirmRequestInput struct {
	Version  int        `json:"version"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
}

type requestDecisionInput struct {
	Version         int    `json:"version"`
	DecisionComment string `json:"decision_comment"`
}

type proposeRequestTimeInput struct {
	Version         int       `json:"version"`
	StartsAt        time.Time `json:"starts_at"`
	EndsAt          time.Time `json:"ends_at"`
	DecisionComment string    `json:"decision_comment"`
}
