package serviceoffers

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

type Work struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	NameRU string `json:"name_ru"`
	Level  string `json:"level"`
}

type Offer struct {
	ID                     string     `json:"id"`
	AutoServicePointID     string     `json:"auto_service_point_id"`
	Work                   *Work      `json:"work"`
	Name                   string     `json:"name"`
	Description            string     `json:"description"`
	DurationMinutes        int        `json:"duration_minutes"`
	PriceKind              string     `json:"price_kind"`
	PriceMinor             *int64     `json:"price_minor"`
	PriceToMinor           *int64     `json:"price_to_minor"`
	Currency               string     `json:"currency"`
	PriceIncludes          string     `json:"price_includes"`
	PriceConditions        string     `json:"price_conditions"`
	PriceUpdatedAt         *time.Time `json:"price_updated_at"`
	PriceUpdatedBy         *string    `json:"-"`
	PriceSourceType        string     `json:"price_source_type"`
	PriceSourceURL         string     `json:"price_source_url"`
	PriceSourceRetrievedAt *time.Time `json:"price_source_retrieved_at"`
	PriceSourceAttribution string     `json:"price_source_attribution"`
	PriceSourceSHA256      []byte     `json:"-"`
	IsActive               bool       `json:"is_active"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

type OfferInput struct {
	WorkID          string `json:"work_id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
	PriceKind       string `json:"price_kind"`
	PriceMinor      *int64 `json:"price_minor"`
	PriceToMinor    *int64 `json:"price_to_minor"`
	Currency        string `json:"currency"`
	PriceIncludes   string `json:"price_includes"`
	PriceConditions string `json:"price_conditions"`
	IsActive        bool   `json:"is_active"`
}

type replaceOfferInput struct {
	OfferInput
	UpdatedAt time.Time `json:"updated_at"`
}

func (input *OfferInput) normalize(currency string) error {
	input.WorkID = strings.TrimSpace(input.WorkID)
	input.Name = strings.Join(strings.Fields(input.Name), " ")
	input.Description = strings.TrimSpace(input.Description)
	input.PriceKind = strings.ToLower(strings.TrimSpace(input.PriceKind))
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	if input.Currency == "" {
		input.Currency = currency
	}
	input.PriceIncludes = strings.ToLower(strings.TrimSpace(input.PriceIncludes))
	input.PriceConditions = strings.TrimSpace(input.PriceConditions)

	if !uuidPattern.MatchString(input.WorkID) {
		return badRequest("work_id must identify an active specialization")
	}
	if input.Name == "" || len([]rune(input.Name)) > 120 {
		return badRequest("Service name must contain 1-120 characters")
	}
	if len([]rune(input.Description)) > 2000 {
		return badRequest("Service description must not exceed 2000 characters")
	}
	if input.DurationMinutes < 1 || input.DurationMinutes > 10080 {
		return badRequest("Service duration must be between 1 and 10080 minutes")
	}
	if input.Currency != currency {
		return badRequest("Service price currency must be " + currency)
	}
	if input.PriceIncludes != "labor" && input.PriceIncludes != "labor_and_parts" {
		return badRequest("Price includes must be labor or labor_and_parts")
	}
	if len([]rune(input.PriceConditions)) > 500 {
		return badRequest("Price conditions must not exceed 500 characters")
	}
	if input.PriceMinor != nil && *input.PriceMinor < 0 || input.PriceToMinor != nil && *input.PriceToMinor < 0 {
		return badRequest("Price amounts must not be negative")
	}

	switch input.PriceKind {
	case "unknown":
		if input.PriceMinor != nil || input.PriceToMinor != nil {
			return badRequest("Unknown price requires empty price amounts")
		}
	case "exact", "from":
		if input.PriceMinor == nil || input.PriceToMinor != nil {
			return badRequest("Exact and from prices require price_minor without price_to_minor")
		}
	case "range":
		if input.PriceMinor == nil || input.PriceToMinor == nil || *input.PriceToMinor < *input.PriceMinor {
			return badRequest("Range price requires 0 <= price_minor <= price_to_minor")
		}
	default:
		return badRequest("Price kind must be unknown, exact, from or range")
	}
	return nil
}

type priceMetadata struct {
	updatedAt   *time.Time
	updatedBy   *string
	sourceType  string
	sourceURL   string
	retrievedAt *time.Time
	attribution string
	sha256      []byte
}

func badRequest(message string) error {
	return echo.NewHTTPError(http.StatusBadRequest, message)
}

func (input OfferInput) hasSamePrice(offer Offer) bool {
	return input.PriceKind == offer.PriceKind &&
		equalOptionalAmount(input.PriceMinor, offer.PriceMinor) &&
		equalOptionalAmount(input.PriceToMinor, offer.PriceToMinor) &&
		input.Currency == offer.Currency &&
		input.PriceIncludes == offer.PriceIncludes &&
		input.PriceConditions == offer.PriceConditions
}

func equalOptionalAmount(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
