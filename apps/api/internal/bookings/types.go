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
	ID                string    `json:"id"`
	BookingResourceID string    `json:"booking_resource_id"`
	ResourceName      string    `json:"resource_name"`
	StartsAt          time.Time `json:"starts_at"`
	EndsAt            time.Time `json:"ends_at"`
}

type SlotsResponse struct {
	Items    []Slot    `json:"items"`
	Services []Service `json:"services"`
	TimeZone string    `json:"time_zone"`
}

type Booking struct {
	ID                 string     `json:"id"`
	AutoServicePointID string     `json:"auto_service_point_id"`
	BookingResourceID  string     `json:"booking_resource_id"`
	SlotID             string     `json:"slot_id"`
	ServiceID          string     `json:"service_id"`
	ClientID           string     `json:"client_id"`
	CustomerName       string     `json:"customer_name"`
	CustomerPhone      string     `json:"customer_phone"`
	VehicleDescription string     `json:"vehicle_description"`
	Comment            string     `json:"comment"`
	StartsAt           time.Time  `json:"starts_at"`
	EndsAt             time.Time  `json:"ends_at"`
	Status             string     `json:"status"`
	CancellationReason string     `json:"cancellation_reason"`
	CancelledAt        *time.Time `json:"cancelled_at"`
	Version            int        `json:"version"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	ServiceName        string     `json:"service_name"`
	ServicePointName   string     `json:"service_point_name"`
	TimeZone           string     `json:"time_zone"`
}

type BookingRequest struct {
	ID                 string     `json:"id"`
	AutoServicePointID string     `json:"auto_service_point_id"`
	BookingResourceID  string     `json:"booking_resource_id"`
	ServiceID          string     `json:"service_id"`
	ClientID           string     `json:"client_id"`
	CustomerName       string     `json:"customer_name"`
	CustomerPhone      string     `json:"customer_phone"`
	VehicleDescription string     `json:"vehicle_description"`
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
	ServiceName        string     `json:"service_name"`
	ServicePointName   string     `json:"service_point_name"`
	TimeZone           string     `json:"time_zone"`
}

type createCustomerInput struct {
	CustomerName       string `json:"customer_name"`
	CustomerPhone      string `json:"customer_phone"`
	VehicleDescription string `json:"vehicle_description"`
	Comment            string `json:"comment"`
}

type createBookingInput struct {
	SlotID    string `json:"slot_id"`
	ServiceID string `json:"service_id"`
	createCustomerInput
}

type createRequestInput struct {
	AutoServicePointID string    `json:"auto_service_point_id"`
	ServiceID          string    `json:"service_id"`
	DesiredStartsAt    time.Time `json:"desired_starts_at"`
	DesiredEndsAt      time.Time `json:"desired_ends_at"`
	createCustomerInput
}

type confirmRequestInput struct {
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
}

type requestDecisionInput struct {
	DecisionComment string `json:"decision_comment"`
}

type proposeRequestTimeInput struct {
	StartsAt        time.Time `json:"starts_at"`
	EndsAt          time.Time `json:"ends_at"`
	DecisionComment string    `json:"decision_comment"`
}
