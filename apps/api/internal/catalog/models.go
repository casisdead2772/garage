package catalog

import (
	"time"

	"pasat/apps/api/internal/openinghours"
	"pasat/apps/api/internal/serviceoffers"
)

type ServiceTag struct {
	Kind   string  `json:"kind"`
	Slug   string  `json:"slug"`
	NameRU string  `json:"name_ru"`
	Level  *string `json:"level,omitempty"`
}

type AutoServicePoint struct {
	ID                string              `json:"id"`
	Name              string              `json:"name"`
	NameRU            string              `json:"name_ru"`
	Category          string              `json:"category"`
	Phone             string              `json:"phone"`
	Address           string              `json:"address"`
	City              string              `json:"city"`
	Latitude          float64             `json:"latitude"`
	Longitude         float64             `json:"longitude"`
	Website           string              `json:"website"`
	OpeningHours      string              `json:"opening_hours"`
	OpeningHoursRules []openinghours.Rule `json:"opening_hours_rules"`
	Description       string              `json:"description"`
	Brand             string              `json:"brand"`
	ImageURL          string              `json:"image_url"`
	TimeZone          string              `json:"time_zone"`
	PriceCategory     string              `json:"price_category"`
	BookingMode       string              `json:"booking_mode"`
	// OnlineBooking is what the service accepts now: none, request, slots or both.
	OnlineBooking string `json:"online_booking"`
	// DayBooking: the car can be left for a day without choosing an hour.
	DayBooking         bool                  `json:"day_booking"`
	ClaimStatus        string                `json:"claim_status"`
	VerificationStatus string                `json:"verification_status"`
	QualityFlags       []string              `json:"quality_flags"`
	Tags               []ServiceTag          `json:"tags"`
	Services           []serviceoffers.Offer `json:"services"`
	SourceURL          string                `json:"source_url"`
	SourceAttribution  string                `json:"source_attribution"`
	UpdatedAt          time.Time             `json:"updated_at"`
}

type TagListResponse struct {
	Items []ServiceTag `json:"items"`
}
