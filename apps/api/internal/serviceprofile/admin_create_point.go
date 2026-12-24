package serviceprofile

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/request"
)

type adminCreatePointInput struct {
	Name              string                 `json:"name"`
	NameRU            string                 `json:"name_ru"`
	Category          string                 `json:"category"`
	Brand             string                 `json:"brand"`
	Phone             string                 `json:"phone"`
	Website           string                 `json:"website"`
	OpeningHours      nullableString         `json:"opening_hours"`
	OpeningHoursRules openingHoursRulesInput `json:"opening_hours_rules"`
	Description       string                 `json:"description"`
	PriceCategory     string                 `json:"price_category"`
	Address           string                 `json:"address"`
	City              string                 `json:"city"`
	Latitude          *float64               `json:"latitude"`
	Longitude         *float64               `json:"longitude"`
	TimeZone          string                 `json:"time_zone"`
}

func (input *adminCreatePointInput) normalize() error {
	input.Name = strings.TrimSpace(input.Name)
	input.NameRU = strings.TrimSpace(input.NameRU)
	input.Category = strings.TrimSpace(input.Category)
	input.Brand = strings.TrimSpace(input.Brand)
	input.Address = strings.TrimSpace(input.Address)
	input.City = strings.TrimSpace(input.City)
	input.TimeZone = strings.TrimSpace(input.TimeZone)
	input.PriceCategory = strings.TrimSpace(input.PriceCategory)
	if input.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Name must not be empty")
	}
	if !validServicePointCategory(input.Category) {
		return echo.NewHTTPError(http.StatusBadRequest, "Unknown auto service point category")
	}
	if input.Address == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Address must not be empty")
	}
	if input.City == "" {
		input.City = "Город"
	}
	if input.TimeZone == "" {
		input.TimeZone = "UTC"
	}
	if input.TimeZone == "Local" {
		return echo.NewHTTPError(http.StatusBadRequest, "Time zone must be a valid IANA name")
	}
	if _, err := time.LoadLocation(input.TimeZone); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Time zone must be a valid IANA name")
	}
	if input.OpeningHours.Set && input.OpeningHours.Value == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "opening_hours must not be null")
	}
	if input.OpeningHoursRules.Set && input.OpeningHoursRules.Null {
		return echo.NewHTTPError(http.StatusBadRequest, "opening_hours_rules must not be null")
	}
	if input.Latitude == nil || *input.Latitude < -90 || *input.Latitude > 90 {
		return echo.NewHTTPError(http.StatusBadRequest, "Latitude must be between -90 and 90")
	}
	if input.Longitude == nil || *input.Longitude < -180 || *input.Longitude > 180 {
		return echo.NewHTTPError(http.StatusBadRequest, "Longitude must be between -180 and 180")
	}
	if input.PriceCategory != "" && input.PriceCategory != "economy" && input.PriceCategory != "medium" && input.PriceCategory != "premium" {
		return echo.NewHTTPError(http.StatusBadRequest, "Price category must be economy, medium or premium")
	}

	phone := nullableString{Set: true, Value: &input.Phone}
	website := nullableString{Set: true, Value: &input.Website}
	description := nullableString{Set: true, Value: &input.Description}
	if err := normalizeProfileFields(&phone, &website, &input.OpeningHours, &description); err != nil {
		return err
	}
	if phone.Value != nil {
		input.Phone = *phone.Value
	} else {
		input.Phone = ""
	}
	if website.Value != nil {
		input.Website = *website.Value
	} else {
		input.Website = ""
	}
	if description.Value != nil {
		input.Description = *description.Value
	} else {
		input.Description = ""
	}
	return nil
}

func (h *Handler) AdminCreatePoint(c echo.Context) error {
	var input adminCreatePointInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.normalize(); err != nil {
		return err
	}
	resolvedHours, err := resolveOpeningHoursPatch(input.OpeningHours, input.OpeningHoursRules)
	if err != nil {
		return err
	}

	point, err := h.service().AdminCreatePoint(c.Request().Context(), input, resolvedHours)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, point)
}
