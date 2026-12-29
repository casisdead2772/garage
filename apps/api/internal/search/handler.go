package search

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	maxRadiusMeters  = 100000
	maxTextLength    = 200
	maxCarMakeLength = 100
)

var tagSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

var allowedCategories = map[string]struct{}{
	"car_repair":         {},
	"car_wash":           {},
	"tyres":              {},
	"vehicle_inspection": {},
	"car_detailing":      {},
}

const maxIDs = 200

var allowedPriceCategories = map[string]struct{}{
	"economy": {},
	"medium":  {},
	"premium": {},
}

type Handler struct {
	service *Service
	weights Weights
}

func NewHandler(service *Service, weights Weights) *Handler {
	return &Handler{service: service, weights: weights}
}

func (h *Handler) Register(e *echo.Echo) {
	e.GET("/api/v1/auto-service-points", h.List)
	e.GET("/api/v1/search/suggest", h.Suggest)
}

func (h *Handler) List(c echo.Context) error {
	query, err := parseQuery(c, h.weights)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	page, err := h.service.List(c.Request().Context(), query)
	if errors.Is(err, errInvalidCursor) {
		return echo.NewHTTPError(http.StatusBadRequest, errInvalidCursor.Error())
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, page)
}

func (h *Handler) Suggest(c echo.Context) error {
	text := strings.TrimSpace(c.QueryParam("q"))
	if len([]rune(text)) > maxTextLength {
		return echo.NewHTTPError(http.StatusBadRequest, "q must contain at most 200 characters")
	}
	suggestions, err := h.service.Suggest(c.Request().Context(), text)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, suggestions)
}

func parseQuery(c echo.Context, weights Weights) (Query, error) {
	result := Query{Limit: 1000, Weights: weights}
	result.Text = strings.TrimSpace(c.QueryParam("q"))
	if len([]rune(result.Text)) > maxTextLength {
		return result, fmt.Errorf("q must contain at most 200 characters")
	}

	result.CarMake = strings.TrimSpace(c.QueryParam("car_make"))
	if len([]rune(result.CarMake)) > maxCarMakeLength {
		return result, fmt.Errorf("car_make must contain at most 100 characters")
	}

	seenCategories := make(map[string]struct{})
	for _, rawValues := range c.QueryParams()["category"] {
		for _, category := range strings.Split(rawValues, ",") {
			category = strings.TrimSpace(category)
			if category == "" {
				continue
			}
			if _, ok := allowedCategories[category]; !ok {
				return result, fmt.Errorf("unknown category %q", category)
			}
			if _, seen := seenCategories[category]; seen {
				continue
			}
			seenCategories[category] = struct{}{}
			result.Categories = append(result.Categories, category)
		}
	}

	var err error
	result.Tags, err = parseTagSlugs(c.QueryParams()["tag"], "tag")
	if err != nil {
		return result, err
	}
	result.Makes, err = parseTagSlugs(c.QueryParams()["make"], "make")
	if err != nil {
		return result, err
	}

	priceValues := c.QueryParams()["price_category"]
	if len(priceValues) > 1 {
		return result, fmt.Errorf("price_category must be provided once")
	}
	if len(priceValues) == 1 {
		result.PriceCategory = strings.TrimSpace(priceValues[0])
		if result.PriceCategory != "" {
			if _, ok := allowedPriceCategories[result.PriceCategory]; !ok {
				return result, fmt.Errorf("price_category must be economy, medium or premium")
			}
		}
	}

	if result.HasPhone, err = queryBool(c, "has_phone"); err != nil {
		return result, err
	}
	if result.HasWebsite, err = queryBool(c, "has_website"); err != nil {
		return result, err
	}
	if result.HasAddress, err = queryBool(c, "has_address"); err != nil {
		return result, err
	}
	if result.ExcludeDuplicates, err = queryBool(c, "exclude_duplicates"); err != nil {
		return result, err
	}
	if result.OpenNow, err = queryBool(c, "open_now"); err != nil {
		return result, err
	}

	if result.Bookable, err = queryBool(c, "bookable"); err != nil {
		return result, err
	}

	if raw := strings.TrimSpace(c.QueryParam("ids")); raw != "" {
		result.IDs = strings.Split(raw, ",")
		if len(result.IDs) > maxIDs || slices.ContainsFunc(result.IDs, func(id string) bool { return !isUUID(id) }) {
			return result, fmt.Errorf("ids must be at most %d comma-separated UUIDs", maxIDs)
		}
	}

	rawLatitude := strings.TrimSpace(c.QueryParam("lat"))
	rawLongitude := strings.TrimSpace(c.QueryParam("lng"))
	rawRadius := strings.TrimSpace(c.QueryParam("radius"))
	if rawLatitude != "" || rawLongitude != "" || rawRadius != "" {
		if rawLatitude == "" || rawLongitude == "" || rawRadius == "" {
			return result, fmt.Errorf("lat, lng and radius must be provided together")
		}
		latitude, parseErr := strconv.ParseFloat(rawLatitude, 64)
		if parseErr != nil || math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 {
			return result, fmt.Errorf("lat must be a finite number between -90 and 90")
		}
		longitude, parseErr := strconv.ParseFloat(rawLongitude, 64)
		if parseErr != nil || math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
			return result, fmt.Errorf("lng must be a finite number between -180 and 180")
		}
		radius, parseErr := strconv.ParseFloat(rawRadius, 64)
		if parseErr != nil || math.IsNaN(radius) || math.IsInf(radius, 0) || radius <= 0 || radius > maxRadiusMeters {
			return result, fmt.Errorf("radius must be a finite number greater than 0 and at most %d meters", maxRadiusMeters)
		}
		result.Radius = &RadiusFilter{Latitude: latitude, Longitude: longitude, RadiusMeters: radius}
	}

	if result.Area, err = parseArea(c.QueryParam("area")); err != nil {
		return result, err
	}
	result.FreeOn = strings.TrimSpace(c.QueryParam("free_on"))
	if result.FreeOn != "" && result.FreeOn != DayToday && result.FreeOn != DayTomorrow {
		if _, err := time.Parse(time.DateOnly, result.FreeOn); err != nil {
			return result, fmt.Errorf("free_on must be today, tomorrow or a date as YYYY-MM-DD")
		}
	}
	result.Sort = strings.TrimSpace(c.QueryParam("sort"))
	switch {
	case result.Sort != "" && result.Sort != SortDistance && result.Sort != SortSoon:
		return result, fmt.Errorf("sort must be distance or soon")
	case result.Sort == SortDistance && result.Radius == nil:
		return result, fmt.Errorf("sort by distance needs lat, lng and radius")
	}

	if rawLimit := c.QueryParam("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil || limit < 1 || limit > 1000 {
			return result, fmt.Errorf("limit must be an integer between 1 and 1000")
		}
		result.Limit = limit
	}
	result.RawCursor = strings.TrimSpace(c.QueryParam("cursor"))
	if len(result.RawCursor) > 4096 {
		return result, fmt.Errorf("cursor is too long")
	}
	return result, nil
}

// parseArea reads "south,west,north,east" in degrees.
func parseArea(raw string) (*Bounds, error) {
	if raw = strings.TrimSpace(raw); raw == "" {
		return nil, nil
	}
	var values []float64
	for _, part := range strings.Split(raw, ",") {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(value) {
			values = nil
			break
		}
		values = append(values, value)
	}
	if len(values) != 4 || values[0] < -90 || values[2] > 90 || values[1] < -180 || values[3] > 180 ||
		values[0] >= values[2] || values[1] >= values[3] {
		return nil, fmt.Errorf("area must be south,west,north,east in degrees")
	}
	return &Bounds{South: values[0], West: values[1], North: values[2], East: values[3]}, nil
}

func parseTagSlugs(rawValues []string, parameter string) ([]string, error) {
	result := make([]string, 0, len(rawValues))
	seen := make(map[string]struct{})
	for _, rawValue := range rawValues {
		for _, slug := range strings.Split(rawValue, ",") {
			slug = strings.TrimSpace(slug)
			if slug == "" {
				continue
			}
			if !tagSlugPattern.MatchString(slug) {
				return nil, fmt.Errorf("invalid %s %q: use lowercase letters, digits and single hyphens", parameter, slug)
			}
			if _, ok := seen[slug]; ok {
				continue
			}
			seen[slug] = struct{}{}
			result = append(result, slug)
		}
	}
	return result, nil
}

func queryBool(c echo.Context, name string) (bool, error) {
	raw := c.QueryParam(name)
	if raw == "" {
		return false, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", name)
	}
	return value, nil
}
