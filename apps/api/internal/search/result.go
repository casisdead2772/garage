package search

import (
	"time"

	"pasat/apps/api/internal/openinghours"
)

type ServiceTag struct {
	Kind   string  `json:"kind"`
	Slug   string  `json:"slug"`
	NameRU string  `json:"name_ru"`
	Level  *string `json:"level,omitempty"`
}

type Result struct {
	ID                string              `json:"id"`
	Name              string              `json:"name"`
	NameRU            string              `json:"name_ru"`
	Category          string              `json:"category"`
	Phone             string              `json:"phone"`
	Address           string              `json:"address"`
	City              string              `json:"city"`
	Latitude          float64             `json:"latitude"`
	Longitude         float64             `json:"longitude"`
	DistanceMeters    *float64            `json:"distance_meters"`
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
	DayBooking         bool         `json:"day_booking"`
	ClaimStatus        string       `json:"claim_status"`
	VerificationStatus string       `json:"verification_status"`
	QualityFlags       []string     `json:"quality_flags"`
	Tags               []ServiceTag `json:"tags"`
	SourceURL          string       `json:"source_url"`
	SourceAttribution  string       `json:"source_attribution"`
	UpdatedAt          time.Time    `json:"updated_at"`
	// MatchedOffers are the offers the text asked for, the priced and cheaper ones first.
	MatchedOffers []MatchedOffer `json:"matched_offers"`

	// Score is the place in the ranking, for reordering within a page.
	Score float64 `json:"-"`
}

type MatchedOffer struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	DurationMinutes int    `json:"duration_minutes"`
	PriceKind       string `json:"price_kind"`
	PriceMinor      *int64 `json:"price_minor"`
	PriceToMinor    *int64 `json:"price_to_minor"`
	Currency        string `json:"currency"`
	PriceIncludes   string `json:"price_includes"`
	PriceConditions string `json:"price_conditions"`
}

type Page struct {
	Items      []Result `json:"items"`
	Total      int      `json:"total"`
	NextCursor *string  `json:"next_cursor"`
	// Interpretation explains how the text was understood. Null without a text.
	Interpretation *Interpretation `json:"interpretation"`
	// Relaxed is the condition that was dropped because nothing matched all of them.
	Relaxed *Part `json:"relaxed"`
	// Limiting is set for an empty result: the chosen filter without which something is found.
	Limiting *LimitingFilter `json:"limiting"`
	// CarMake is the recognised make of the customer's car.
	CarMake *MakeName `json:"car_make"`
}

// LimitingFilter names a request parameter that hides all results.
type LimitingFilter struct {
	Parameter string `json:"parameter"`
	Total     int    `json:"total"`
}

type MakeName struct {
	Slug   string `json:"slug"`
	NameRU string `json:"name_ru"`
}
