// Package workreports holds the report of a service about a finished visit:
// works, parts, prices and mileage. A member of the service fills in a draft by
// hand or from a photo of the work sheet and sends it; the driver then adds it
// to the garage. Nothing reaches the garage without the driver.
package workreports

import (
	"encoding/json"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/phonenumber"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

const (
	statusDraft     = "draft"
	statusCompleted = "completed"

	kindLabor = "labor"
	kindPart  = "part"

	maxItems       = 40
	maxQuantity    = 10_000
	maxPriceMinor  = 1_000_000_000
	maxOdometerKm  = 2_000_000
	maxRepeatMonth = 240
)

// Item is one line of a report.
type Item struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	WorkTagID *string `json:"work_tag_id"`
	Quantity  float64 `json:"quantity"`
	Unit      string  `json:"unit"`
	// UnitPriceMinor and TotalMinor are in the currency of the report.
	UnitPriceMinor int64 `json:"unit_price_minor"`
	TotalMinor     int64 `json:"total_minor"`
	// The interval that the service advises.
	RepeatEveryKm     *int `json:"repeat_every_km"`
	RepeatEveryMonths *int `json:"repeat_every_months"`
}

// Photo is served only to members of the service and to the driver.
type Photo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	CreatedAt   time.Time `json:"created_at"`
	// RecognitionStatus is none, complete, partial or unreadable.
	RecognitionStatus string          `json:"recognition_status,omitempty"`
	Recognition       json.RawMessage `json:"recognition,omitempty"`
}

// Report is the common part of what the two sides see.
type Report struct {
	ID                 string     `json:"id"`
	AutoServicePointID string     `json:"auto_service_point_id"`
	ServicePointName   string     `json:"service_point_name"`
	DocumentNumber     string     `json:"document_number"`
	Status             string     `json:"status"`
	Version            int        `json:"version"`
	BookingID          *string    `json:"booking_id"`
	BookingRequestID   *string    `json:"booking_request_id"`
	CustomerName       string     `json:"customer_name"`
	CustomerPhone      string     `json:"customer_phone"`
	GarageVehicleID    *string    `json:"garage_vehicle_id"`
	VehicleDescription string     `json:"vehicle_description"`
	VehiclePlate       string     `json:"vehicle_plate"`
	OdometerKm         *int       `json:"odometer_km"`
	PerformedOn        string     `json:"performed_on"`
	Recommendations    string     `json:"recommendations"`
	Currency           string     `json:"currency"`
	LaborTotalMinor    int64      `json:"labor_total_minor"`
	PartsTotalMinor    int64      `json:"parts_total_minor"`
	TotalMinor         int64      `json:"total_minor"`
	CompletedAt        *time.Time `json:"completed_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	Items              []Item     `json:"items"`
	Photos             []Photo    `json:"photos"`
	clientID           *string
	pointZone          string
}

// ServiceReport is the view of the service.
type ServiceReport struct {
	Report
	// Recognition is empty when photos cannot be recognised, or "demo" for the
	// mock, whose result has nothing to do with the photo.
	Recognition string `json:"recognition"`
}

// DriverReport is the view of the driver; it is always a sent report.
type DriverReport struct {
	Report
	// Garage is nil until the report is added to the garage.
	Garage *GarageLink `json:"garage"`
}

type GarageLink struct {
	EntryID   string `json:"entry_id"`
	VehicleID string `json:"vehicle_id"`
	// AcceptedVersion is nil after the driver has changed the facts of the record.
	AcceptedVersion *int `json:"accepted_version"`
	IsDeleted       bool `json:"is_deleted"`
}

type createInput struct {
	BookingID        string `json:"booking_id"`
	BookingRequestID string `json:"booking_request_id"`
	customerInput
}

// customerInput describes a customer without a booking.
type customerInput struct {
	CustomerName       string `json:"customer_name"`
	CustomerPhone      string `json:"customer_phone"`
	VehicleDescription string `json:"vehicle_description"`
	VehiclePlate       string `json:"vehicle_plate"`
}

type itemInput struct {
	Kind              string  `json:"kind"`
	Title             string  `json:"title"`
	WorkTagID         *string `json:"work_tag_id"`
	Quantity          float64 `json:"quantity"`
	Unit              string  `json:"unit"`
	UnitPriceMinor    int64   `json:"unit_price_minor"`
	RepeatEveryKm     *int    `json:"repeat_every_km"`
	RepeatEveryMonths *int    `json:"repeat_every_months"`
}

// reportInput is the whole report: both a saved draft and a sent report
// replace everything that was stored.
type reportInput struct {
	Version int `json:"version"`
	customerInput
	PerformedOn     string      `json:"performed_on"`
	OdometerKm      *int        `json:"odometer_km"`
	Recommendations string      `json:"recommendations"`
	Items           []itemInput `json:"items"`
	// TotalMinor is the sum that the member saw; another sum is refused.
	TotalMinor int64 `json:"total_minor"`
}

type acceptInput struct {
	Version   int    `json:"version"`
	VehicleID string `json:"vehicle_id"`
	// Reminders are the choices where a work fits several reminders.
	Reminders []reminderChoice `json:"reminders"`
}

type reminderChoice struct {
	ItemID     string `json:"item_id"`
	ReminderID string `json:"reminder_id"`
}

// AcceptedReport tells the driver what has changed in the garage.
type AcceptedReport struct {
	EntryID   string          `json:"entry_id"`
	VehicleID string          `json:"vehicle_id"`
	Moved     []MovedReminder `json:"moved"`
	Unmatched []UnmatchedWork `json:"unmatched"`
}

type MovedReminder struct {
	ID                string  `json:"id"`
	Title             string  `json:"title"`
	NextDueDate       *string `json:"next_due_date"`
	NextDueOdometerKm *int    `json:"next_due_odometer_km"`
	NeedsOdometer     bool    `json:"needs_odometer"`
}

// UnmatchedWork moved nothing. With candidates the driver chooses one of them,
// without them a new reminder with this interval can be created.
type UnmatchedWork struct {
	ItemID            string              `json:"item_id"`
	Title             string              `json:"title"`
	WorkTagID         *string             `json:"work_tag_id"`
	RepeatEveryKm     *int                `json:"repeat_every_km"`
	RepeatEveryMonths *int                `json:"repeat_every_months"`
	Candidates        []ReminderCandidate `json:"candidates"`
}

type ReminderCandidate struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func badRequest(message string) error { return echo.NewHTTPError(http.StatusBadRequest, message) }

func notFound(message string) error { return echo.NewHTTPError(http.StatusNotFound, message) }

func conflict(message string) error { return echo.NewHTTPError(http.StatusConflict, message) }

func (input *customerInput) normalize() error {
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	input.VehicleDescription = strings.TrimSpace(input.VehicleDescription)
	input.VehiclePlate = strings.TrimSpace(input.VehiclePlate)
	if input.CustomerName == "" || length(input.CustomerName) > 200 {
		return badRequest("customer_name must contain between 1 and 200 characters")
	}
	// A customer without a phone gets the report by a link.
	if input.CustomerPhone = strings.TrimSpace(input.CustomerPhone); input.CustomerPhone != "" {
		phone, err := phonenumber.Normalize(input.CustomerPhone)
		if err != nil {
			return badRequest("customer_phone must use international E.164 format")
		}
		input.CustomerPhone = phone
	}
	if length(input.VehicleDescription) > 500 || length(input.VehiclePlate) > 32 {
		return badRequest("vehicle_description or vehicle_plate is too long")
	}
	return nil
}

func (input *createInput) normalize() error {
	if input.BookingID == "" && input.BookingRequestID == "" {
		return input.customerInput.normalize()
	}
	if input.BookingID != "" && input.BookingRequestID != "" || input.customerInput != (customerInput{}) {
		return badRequest("Send one of booking_id, booking_request_id and the customer")
	}
	if !uuidPattern.MatchString(input.BookingID + input.BookingRequestID) {
		return badRequest("booking_id or booking_request_id must be a UUID")
	}
	return nil
}

func (input *reportInput) normalize() error {
	if input.Version < 1 {
		return badRequest("version is required")
	}
	if err := input.customerInput.normalize(); err != nil {
		return err
	}
	if _, err := time.Parse(time.DateOnly, input.PerformedOn); err != nil {
		return badRequest("performed_on must be a date in YYYY-MM-DD format")
	}
	if input.OdometerKm != nil && (*input.OdometerKm < 0 || *input.OdometerKm > maxOdometerKm) {
		return badRequest("odometer_km must be between 0 and 2000000")
	}
	if input.Recommendations = strings.TrimSpace(input.Recommendations); length(input.Recommendations) > 3000 {
		return badRequest("recommendations must contain at most 3000 characters")
	}
	if len(input.Items) > maxItems {
		return badRequest("A report may contain at most 40 lines")
	}
	for index := range input.Items {
		if err := input.Items[index].normalize(); err != nil {
			return err
		}
	}
	return nil
}

func (item *itemInput) normalize() error {
	item.Title, item.Unit = strings.TrimSpace(item.Title), strings.TrimSpace(item.Unit)
	switch {
	case item.Kind != kindLabor && item.Kind != kindPart:
		return badRequest("kind must be labor or part")
	case item.Title == "" || length(item.Title) > 200:
		return badRequest("The title of a line must contain between 1 and 200 characters")
	case length(item.Unit) > 20:
		return badRequest("unit must contain at most 20 characters")
	case item.WorkTagID != nil && !uuidPattern.MatchString(*item.WorkTagID):
		return badRequest("work_tag_id must be a UUID or null")
	case math.IsNaN(item.Quantity) || item.Quantity < 0.001 || item.Quantity > maxQuantity:
		return badRequest("quantity must be between 0.001 and 10000")
	case item.UnitPriceMinor < 0 || item.UnitPriceMinor > maxPriceMinor:
		return badRequest("unit_price_minor is out of range")
	case item.RepeatEveryKm != nil && (*item.RepeatEveryKm < 1 || *item.RepeatEveryKm > maxOdometerKm),
		item.RepeatEveryMonths != nil && (*item.RepeatEveryMonths < 1 || *item.RepeatEveryMonths > maxRepeatMonth):
		return badRequest("The repeat interval is out of range")
	}
	if item.Unit == "" {
		item.Unit = "шт"
	}
	return nil
}

// thousandths is the quantity as it is stored, with three decimals.
func (item itemInput) thousandths() int64 { return int64(math.Round(item.Quantity * 1000)) }

// totalMinor rounds half up, as the check of the table does.
func (item itemInput) totalMinor() int64 {
	return (item.thousandths()*item.UnitPriceMinor + 500) / 1000
}

func (input reportInput) totals() (labor, parts int64) {
	for _, item := range input.Items {
		if item.Kind == kindLabor {
			labor += item.totalMinor()
		} else {
			parts += item.totalMinor()
		}
	}
	return labor, parts
}

func (input *acceptInput) normalize() error {
	if input.Version < 1 {
		return badRequest("version is required")
	}
	if !uuidPattern.MatchString(input.VehicleID) {
		return badRequest("vehicle_id must be a UUID")
	}
	for _, choice := range input.Reminders {
		if !uuidPattern.MatchString(choice.ItemID) || !uuidPattern.MatchString(choice.ReminderID) {
			return badRequest("reminders must contain UUIDs")
		}
	}
	return nil
}

func length(value string) int { return len([]rune(value)) }
