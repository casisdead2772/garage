package garage

import (
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var vinPattern = regexp.MustCompile(`^[A-Z0-9]{5,17}$`)

type Vehicle struct {
	ID                string    `json:"id"`
	Make              string    `json:"make"`
	Model             string    `json:"model"`
	ModelYear         *int      `json:"model_year"`
	LicensePlate      string    `json:"license_plate"`
	CurrentOdometerKm *int      `json:"current_odometer_km"`
	Notes             string    `json:"notes"`
	EntriesCount      int       `json:"entries_count"`
	TotalCostMinor    int64     `json:"total_cost_minor"`
	Currency          string    `json:"currency"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	MakeTagID         *string   `json:"make_tag_id"`
	VIN               string    `json:"vin"`
	// OverdueCount counts works and documents whose time has come.
	OverdueCount int `json:"overdue_count"`
}

type VehicleDetail struct {
	Vehicle
	// OdometerUpdatedOn is the day of the last known reading, if any.
	OdometerUpdatedOn *string               `json:"odometer_updated_on"`
	OdometerEstimate  *OdometerEstimate     `json:"odometer_estimate"`
	Costs             CostSummary           `json:"costs"`
	Documents         []Document            `json:"documents"`
	Entries           []MaintenanceEntry    `json:"entries"`
	Reminders         []MaintenanceReminder `json:"reminders"`
	FuelEntries       []FuelEntry           `json:"fuel_entries"`
	FuelStats         FuelStats             `json:"fuel_stats"`
}

type FuelEntry struct {
	ID                         string    `json:"id"`
	VehicleID                  string    `json:"vehicle_id"`
	FueledOn                   string    `json:"fueled_on"`
	OdometerKm                 int       `json:"odometer_km"`
	Liters                     float64   `json:"liters"`
	CostMinor                  *int64    `json:"cost_minor"`
	Currency                   string    `json:"currency"`
	FullTank                   bool      `json:"full_tank"`
	Station                    string    `json:"station"`
	Notes                      string    `json:"notes"`
	DistanceFromPreviousFullKm *int      `json:"distance_from_previous_full_km"`
	ConsumptionL100km          *float64  `json:"consumption_l_100km"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
	// MissedPrevious: a refuelling before this one was not recorded.
	MissedPrevious bool `json:"missed_previous"`
	// PossibleMissedRefuel: the consumption is far below the usual one.
	PossibleMissedRefuel bool         `json:"possible_missed_refuel"`
	Files                []StoredFile `json:"files"`
}

type FuelStats struct {
	TotalLiters              float64  `json:"total_liters"`
	TotalCostMinor           int64    `json:"total_cost_minor"`
	Currency                 string   `json:"currency"`
	TrackedDistanceKm        int      `json:"tracked_distance_km"`
	LatestConsumptionL100km  *float64 `json:"latest_consumption_l_100km"`
	AverageConsumptionL100km *float64 `json:"average_consumption_l_100km"`
}

type MaintenanceEntry struct {
	ID          string    `json:"id"`
	VehicleID   string    `json:"vehicle_id"`
	ReminderID  *string   `json:"reminder_id"`
	Title       string    `json:"title"`
	PerformedOn string    `json:"performed_on"`
	OdometerKm  *int      `json:"odometer_km"`
	CostMinor   *int64    `json:"cost_minor"`
	Currency    string    `json:"currency"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	WorkTagID   *string   `json:"work_tag_id"`
	// ReminderIDs lists every reminder this work moved; ReminderID is the first of them.
	ReminderIDs []string     `json:"reminder_ids"`
	Files       []StoredFile `json:"files"`
	// WorkOrderID is the service report that the record came from.
	WorkOrderID *string `json:"work_order_id"`
	// ServiceConfirmed: the facts are still the ones from that report.
	ServiceConfirmed bool `json:"service_confirmed"`
	workGroup        string
}

type MaintenanceReminder struct {
	ID                string    `json:"id"`
	VehicleID         string    `json:"vehicle_id"`
	Title             string    `json:"title"`
	RepeatEveryKm     *int      `json:"repeat_every_km"`
	RepeatEveryMonths *int      `json:"repeat_every_months"`
	IsActive          bool      `json:"is_active"`
	LastPerformedOn   *string   `json:"last_performed_on"`
	LastOdometerKm    *int      `json:"last_odometer_km"`
	NextDueDate       *string   `json:"next_due_date"`
	NextDueOdometerKm *int      `json:"next_due_odometer_km"`
	RemainingKm       *int      `json:"remaining_km"`
	IsOverdue         bool      `json:"is_overdue"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	WorkTagID         *string   `json:"work_tag_id"`
	LastEntryID       *string   `json:"last_entry_id"`
	// NeedsOdometer: the last work has no mileage, so the due mileage did not move.
	NeedsOdometer bool `json:"needs_odometer"`
}

type vehicleInput struct {
	Make              string `json:"make"`
	Model             string `json:"model"`
	ModelYear         *int   `json:"model_year"`
	LicensePlate      string `json:"license_plate"`
	CurrentOdometerKm *int   `json:"current_odometer_km"`
	Notes             string `json:"notes"`
	// The fields below are optional; without them the stored values stay.
	VIN       *string    `json:"vin"`
	MakeTagID optionalID `json:"make_tag_id"`
}

type maintenanceEntryInput struct {
	Title       string `json:"title"`
	PerformedOn string `json:"performed_on"`
	OdometerKm  *int   `json:"odometer_km"`
	CostMinor   *int64 `json:"cost_minor"`
	Notes       string `json:"notes"`
	// ReminderID: null means no reminder; when absent, the work tag finds it.
	ReminderID        optionalID `json:"reminder_id"`
	RepeatEveryKm     *int       `json:"repeat_every_km"`
	RepeatEveryMonths *int       `json:"repeat_every_months"`
	WorkTagID         optionalID `json:"work_tag_id"`
}

type maintenanceReminderInput struct {
	Title             string     `json:"title"`
	RepeatEveryKm     *int       `json:"repeat_every_km"`
	RepeatEveryMonths *int       `json:"repeat_every_months"`
	NextDueDate       *string    `json:"next_due_date"`
	NextDueOdometerKm *int       `json:"next_due_odometer_km"`
	IsActive          bool       `json:"is_active"`
	WorkTagID         optionalID `json:"work_tag_id"`
}

type fuelEntryInput struct {
	FueledOn   string  `json:"fueled_on"`
	OdometerKm int     `json:"odometer_km"`
	Liters     float64 `json:"liters"`
	CostMinor  *int64  `json:"cost_minor"`
	FullTank   bool    `json:"full_tank"`
	Station    string  `json:"station"`
	Notes      string  `json:"notes"`
	// MissedPrevious is optional; without it the stored value stays.
	MissedPrevious *bool `json:"missed_previous"`
}

func (input *vehicleInput) validate() error {
	input.Make = strings.TrimSpace(input.Make)
	input.Model = strings.TrimSpace(input.Model)
	input.LicensePlate = strings.TrimSpace(input.LicensePlate)
	input.Notes = strings.TrimSpace(input.Notes)
	if input.Make == "" || runeLen(input.Make) > 80 || input.Model == "" || runeLen(input.Model) > 120 {
		return echo.NewHTTPError(http.StatusBadRequest, "Make and model are required and must be at most 80 and 120 characters")
	}
	if input.VIN != nil {
		vin := strings.ToUpper(strings.Join(strings.Fields(*input.VIN), ""))
		if vin != "" && !vinPattern.MatchString(vin) {
			return echo.NewHTTPError(http.StatusBadRequest, "VIN must contain 5 to 17 Latin letters and digits")
		}
		input.VIN = &vin
	}
	if err := input.MakeTagID.validate("make tag id"); err != nil {
		return err
	}
	if input.ModelYear != nil && (*input.ModelYear < 1900 || *input.ModelYear > 2200) {
		return echo.NewHTTPError(http.StatusBadRequest, "Model year must be between 1900 and 2200")
	}
	if runeLen(input.LicensePlate) > 32 || input.CurrentOdometerKm != nil && (*input.CurrentOdometerKm < 0 || *input.CurrentOdometerKm > 2000000) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid license plate or odometer")
	}
	if runeLen(input.Notes) > 5000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Notes must contain at most 5000 characters")
	}
	return nil
}

func (input *maintenanceEntryInput) validate(location *time.Location) error {
	input.Title = strings.TrimSpace(input.Title)
	input.Notes = strings.TrimSpace(input.Notes)
	if input.Title == "" || runeLen(input.Title) > 200 {
		return echo.NewHTTPError(http.StatusBadRequest, "Title is required and must contain at most 200 characters")
	}
	performedOn, err := time.Parse("2006-01-02", input.PerformedOn)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Performed on must be a date in YYYY-MM-DD format")
	}
	today := time.Now().In(location)
	if performedOn.After(today) {
		return echo.NewHTTPError(http.StatusBadRequest, "Performed on cannot be in the future")
	}
	if input.OdometerKm != nil && !validOdometer(*input.OdometerKm) || input.CostMinor != nil && *input.CostMinor < 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid odometer or cost")
	}
	if runeLen(input.Notes) > 10000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Notes must contain at most 10000 characters")
	}
	if err := input.ReminderID.validate("reminder id"); err != nil {
		return err
	}
	if err := input.WorkTagID.validate("work tag id"); err != nil {
		return err
	}
	return validateIntervals(input.RepeatEveryKm, input.RepeatEveryMonths, false)
}

func (input *fuelEntryInput) validate(location *time.Location) error {
	input.Station = strings.TrimSpace(input.Station)
	input.Notes = strings.TrimSpace(input.Notes)
	fueledOn, err := time.Parse("2006-01-02", input.FueledOn)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Fueled on must be a date in YYYY-MM-DD format")
	}
	today := time.Now().In(location)
	if fueledOn.After(today) {
		return echo.NewHTTPError(http.StatusBadRequest, "Fueled on cannot be in the future")
	}
	if input.OdometerKm < 0 || input.OdometerKm > 2000000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid odometer")
	}
	if math.IsNaN(input.Liters) || math.IsInf(input.Liters, 0) || input.Liters <= 0 || input.Liters > 2000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Liters must be greater than 0 and at most 2000")
	}
	if input.CostMinor != nil && *input.CostMinor < 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid cost")
	}
	if runeLen(input.Station) > 200 || runeLen(input.Notes) > 10000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Station or notes are too long")
	}
	return nil
}

func (input *maintenanceReminderInput) validate() error {
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" || runeLen(input.Title) > 200 {
		return echo.NewHTTPError(http.StatusBadRequest, "Title is required and must contain at most 200 characters")
	}
	if err := validateIntervals(input.RepeatEveryKm, input.RepeatEveryMonths, false); err != nil {
		return err
	}
	if err := input.WorkTagID.validate("work tag id"); err != nil {
		return err
	}
	if input.NextDueDate == nil && input.NextDueOdometerKm == nil && input.RepeatEveryKm == nil && input.RepeatEveryMonths == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one due date, odometer or repeat interval is required")
	}
	if input.NextDueDate != nil {
		if _, err := time.Parse("2006-01-02", *input.NextDueDate); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Next due date must be in YYYY-MM-DD format")
		}
	}
	if input.NextDueOdometerKm != nil && (*input.NextDueOdometerKm < 0 || *input.NextDueOdometerKm > 2000000) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid next due odometer")
	}
	return nil
}

func (input *maintenanceReminderInput) requireDue() error {
	if input.NextDueDate == nil && input.NextDueOdometerKm == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one due date or odometer is required")
	}
	return nil
}

func validateIntervals(km, months *int, required bool) error {
	if required && km == nil && months == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one repeat interval is required")
	}
	if km != nil && (*km < 1 || *km > 2000000) || months != nil && (*months < 1 || *months > 240) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid repeat interval")
	}
	return nil
}

func validOdometer(value int) bool {
	return value >= 0 && value <= 2000000
}

func runeLen(value string) int {
	return len([]rune(value))
}
