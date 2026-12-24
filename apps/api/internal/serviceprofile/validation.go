package serviceprofile

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/openinghours"
)

const (
	maxWebsiteLength      = 2048
	maxOpeningHoursLength = 1000
	maxDescriptionLength  = 5000
	maxEvidenceURLLength  = 2048
	maxCommentLength      = 2000
)

var normalizedPhonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
var phoneFormatting = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")

func (input *updatePointInput) normalize() error {
	if !input.Phone.Set && !input.Website.Set && !input.OpeningHours.Set && !input.OpeningHoursRules.Set && !input.Description.Set {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one editable profile field is required")
	}
	return normalizeProfileFields(&input.Phone, &input.Website, &input.OpeningHours, &input.Description)
}

func (input *adminUpdatePointInput) normalize() error {
	if !input.Name.Set && !input.NameRU.Set && !input.Category.Set && !input.Brand.Set &&
		!input.Phone.Set && !input.Website.Set && !input.OpeningHours.Set && !input.OpeningHoursRules.Set &&
		!input.Description.Set && !input.PriceCategory.Set {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one editable profile field is required")
	}
	if input.Name.Set {
		if input.Name.Value == nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Name must not be empty")
		}
		value := strings.TrimSpace(*input.Name.Value)
		if value == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "Name must not be empty")
		}
		input.Name.Value = &value
	}
	if input.NameRU.Set {
		input.NameRU.Value = normalizeOptionalText(input.NameRU.Value)
	}
	if input.Category.Set {
		if input.Category.Value == nil || !validServicePointCategory(strings.TrimSpace(*input.Category.Value)) {
			return echo.NewHTTPError(http.StatusBadRequest, "Unknown auto service point category")
		}
		value := strings.TrimSpace(*input.Category.Value)
		input.Category.Value = &value
	}
	if input.Brand.Set {
		input.Brand.Value = normalizeOptionalText(input.Brand.Value)
	}
	if input.PriceCategory.Set {
		value, err := normalizeNullable(input.PriceCategory.Value, func(raw string) (string, error) {
			value := strings.TrimSpace(raw)
			if value != "economy" && value != "medium" && value != "premium" {
				return "", fmt.Errorf("unknown price category")
			}
			return value, nil
		})
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Price category must be economy, medium or premium")
		}
		input.PriceCategory.Value = value
	}
	return normalizeProfileFields(&input.Phone, &input.Website, &input.OpeningHours, &input.Description)
}

func resolveOpeningHoursPatch(legacy nullableString, rulesInput openingHoursRulesInput) (resolvedOpeningHours, error) {
	if legacy.Set && rulesInput.Set {
		return resolvedOpeningHours{}, echo.NewHTTPError(http.StatusBadRequest, "opening_hours and opening_hours_rules are mutually exclusive")
	}
	if rulesInput.Set {
		resolved := resolvedOpeningHours{Changed: true, ReplaceRules: true}
		if rulesInput.Null {
			return resolved, nil
		}
		rules, err := openinghours.NormalizeWeek(rulesInput.Value)
		if err != nil {
			return resolvedOpeningHours{}, echo.NewHTTPError(http.StatusBadRequest, "opening_hours_rules must contain a complete week of valid non-overlapping intervals")
		}
		canonical := openinghours.Canonical(rules)
		resolved.Value = &canonical
		resolved.Rules = rules
		return resolved, nil
	}
	if legacy.Set {
		return resolvedOpeningHours{Changed: true, Value: legacy.Value, ReplaceRules: true}, nil
	}
	return resolvedOpeningHours{}, nil
}

func parseExpectedUpdatedAt(raw string) (time.Time, error) {
	value, err := time.Parse(time.RFC3339Nano, raw)
	if raw == "" || err != nil {
		return time.Time{}, echo.NewHTTPError(http.StatusBadRequest, "updated_at is required and must be an RFC 3339 timestamp")
	}
	return value, nil
}

func normalizeProfileFields(phone, website, openingHours, description *nullableString) error {
	if phone.Set {
		value, err := normalizeNullable(phone.Value, normalizePhone)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Phone must use international E.164 format")
		}
		phone.Value = value
	}
	if website.Set {
		value, err := normalizeNullable(website.Value, func(raw string) (string, error) {
			return normalizeHTTPURL(raw, maxWebsiteLength)
		})
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Website must be a valid HTTP(S) URL")
		}
		website.Value = value
	}
	if openingHours.Set {
		value, err := normalizeText(openingHours.Value, maxOpeningHoursLength)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Opening hours must contain at most 1000 characters")
		}
		openingHours.Value = value
	}
	if description.Set {
		value, err := normalizeText(description.Value, maxDescriptionLength)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Description must contain at most 5000 characters")
		}
		description.Value = value
	}
	return nil
}

func normalizeOptionalText(raw *string) *string {
	if raw == nil {
		return nil
	}
	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil
	}
	return &value
}

func validServicePointCategory(value string) bool {
	switch value {
	case "car_repair", "car_wash", "tyres", "vehicle_inspection", "car_detailing":
		return true
	default:
		return false
	}
}

func normalizeNullable(raw *string, normalize func(string) (string, error)) (*string, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	value, err := normalize(*raw)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func normalizeText(raw *string, maxLength int) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil, nil
	}
	if len([]rune(value)) > maxLength {
		return nil, fmt.Errorf("text is too long")
	}
	return &value, nil
}

func normalizePhone(raw string) (string, error) {
	if len([]rune(raw)) > 64 {
		return "", fmt.Errorf("phone is too long")
	}
	value := phoneFormatting.Replace(strings.TrimSpace(raw))
	if strings.HasPrefix(value, "00") {
		value = "+" + value[2:]
	}
	if !normalizedPhonePattern.MatchString(value) {
		return "", fmt.Errorf("phone is not E.164")
	}
	return value, nil
}

func normalizeHTTPURL(raw string, maxLength int) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" || len([]rune(value)) > maxLength || strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) >= 0 {
		return "", fmt.Errorf("invalid URL")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Opaque != "" || parsed.User != nil || parsed.Hostname() == "" {
		return "", fmt.Errorf("invalid URL")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("unsupported URL scheme")
	}
	// Accessing Port validates a numeric port in net/url. Userinfo and control
	// characters were rejected above; this API never dereferences the URL.
	port := parsed.Port()
	hostname := strings.ToLower(parsed.Hostname())
	if hostname == "" {
		return "", fmt.Errorf("invalid URL host")
	}
	if port != "" && !((parsed.Scheme == "http" && port == "80") || (parsed.Scheme == "https" && port == "443")) {
		parsed.Host = net.JoinHostPort(hostname, port)
	} else if strings.Contains(hostname, ":") {
		parsed.Host = "[" + hostname + "]"
	} else {
		parsed.Host = hostname
	}
	normalized := parsed.String()
	if len([]rune(normalized)) > maxLength {
		return "", fmt.Errorf("URL is too long")
	}
	return normalized, nil
}

func normalizeEvidence(input *evidenceInput) error {
	evidenceURL, err := normalizeHTTPURL(input.URL, maxEvidenceURLLength)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Evidence URL must be a valid HTTP(S) URL")
	}
	input.URL = evidenceURL
	input.Comment = strings.TrimSpace(input.Comment)
	if len([]rune(input.Comment)) < 3 || len([]rune(input.Comment)) > maxCommentLength {
		return echo.NewHTTPError(http.StatusBadRequest, "Evidence comment must contain between 3 and 2000 characters")
	}
	return nil
}
