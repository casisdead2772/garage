package serviceprofile

import (
	"bytes"
	"encoding/json"
	"regexp"
	"time"

	"pasat/apps/api/internal/openinghours"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// nullableString distinguishes an omitted JSON field from an explicit null.
type nullableString struct {
	Set   bool
	Value *string
}

func (v *nullableString) UnmarshalJSON(data []byte) error {
	v.Set = true
	if string(data) == "null" {
		v.Value = nil
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	v.Value = &value
	return nil
}

type openingHoursRulesInput struct {
	Set   bool
	Null  bool
	Value []openinghours.Rule
}

func (v *openingHoursRulesInput) UnmarshalJSON(data []byte) error {
	v.Set = true
	if string(data) == "null" {
		v.Null = true
		v.Value = nil
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&v.Value); err != nil {
		return err
	}
	return nil
}

type resolvedOpeningHours struct {
	Changed      bool
	Value        *string
	Rules        []openinghours.Rule
	ReplaceRules bool
}

type updatePointInput struct {
	UpdatedAt         string                 `json:"updated_at"`
	Phone             nullableString         `json:"phone"`
	Website           nullableString         `json:"website"`
	OpeningHours      nullableString         `json:"opening_hours"`
	OpeningHoursRules openingHoursRulesInput `json:"opening_hours_rules"`
	Description       nullableString         `json:"description"`
}

type adminUpdatePointInput struct {
	UpdatedAt          string                 `json:"updated_at"`
	Name               nullableString         `json:"name"`
	NameRU             nullableString         `json:"name_ru"`
	Category           nullableString         `json:"category"`
	Brand              nullableString         `json:"brand"`
	Phone              nullableString         `json:"phone"`
	Website            nullableString         `json:"website"`
	OpeningHours       nullableString         `json:"opening_hours"`
	OpeningHoursRules  openingHoursRulesInput `json:"opening_hours_rules"`
	Description        nullableString         `json:"description"`
	PriceCategory      nullableString         `json:"price_category"`
	TimeZone           nullableString         `json:"time_zone"`
	BookingMode        nullableString         `json:"booking_mode"`
	VerificationStatus nullableString         `json:"verification_status"`
	OperatorName       nullableString         `json:"operator_name"`
	adminLocationPatch
	// IsActive false hides a closed service from the catalog and booking.
	IsActive *bool `json:"is_active"`
}

// adminLocationPatch is shared with the cabinet: both must send a pair of coordinates.
type adminLocationPatch struct {
	Address     nullableString `json:"address"`
	City        nullableString `json:"city"`
	Street      nullableString `json:"street"`
	HouseNumber nullableString `json:"housenumber"`
	Postcode    nullableString `json:"postcode"`
	Latitude    *float64       `json:"latitude"`
	Longitude   *float64       `json:"longitude"`
}

// Point is the service-cabinet representation of a point. Nullable profile
// fields remain null in responses instead of being conflated with empty text.
type Point struct {
	ID                 string              `json:"id"`
	Name               string              `json:"name"`
	NameRU             *string             `json:"name_ru"`
	Category           string              `json:"category"`
	Brand              *string             `json:"brand"`
	Phone              *string             `json:"phone"`
	Website            *string             `json:"website"`
	ImageURL           *string             `json:"image_url"`
	OpeningHours       *string             `json:"opening_hours"`
	OpeningHoursRules  []openinghours.Rule `json:"opening_hours_rules"`
	Description        *string             `json:"description"`
	OperatorName       *string             `json:"operator_name"`
	Address            *string             `json:"address"`
	Street             *string             `json:"street"`
	HouseNumber        *string             `json:"housenumber"`
	Postcode           *string             `json:"postcode"`
	City               string              `json:"city"`
	Latitude           float64             `json:"latitude"`
	Longitude          float64             `json:"longitude"`
	TimeZone           string              `json:"time_zone"`
	PriceCategory      *string             `json:"price_category"`
	BookingMode        string              `json:"booking_mode"`
	ClaimStatus        string              `json:"claim_status"`
	VerificationStatus string              `json:"verification_status"`
	IsActive           bool                `json:"is_active"`
	QualityFlags       []string            `json:"quality_flags"`
	MembershipRole     string              `json:"membership_role,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
}

type TagSummary struct {
	ID       string  `json:"id"`
	Kind     string  `json:"kind"`
	Slug     string  `json:"slug"`
	NameRU   string  `json:"name_ru"`
	Level    *string `json:"level,omitempty"`
	IsActive bool    `json:"is_active"`
}

type PointTag struct {
	Tag             TagSummary      `json:"tag"`
	Status          string          `json:"status"`
	RequestedBy     *string         `json:"requested_by"`
	Evidence        json.RawMessage `json:"evidence"`
	VerifiedBy      *string         `json:"verified_by"`
	VerifiedAt      *time.Time      `json:"verified_at"`
	RejectionReason string          `json:"rejection_reason"`
	CreatedAt       time.Time       `json:"created_at"`
}

type PointSummary struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type RequesterSummary struct {
	ID          string `json:"id"`
	Phone       string `json:"phone"`
	DisplayName string `json:"display_name"`
}

type AdminTagRequest struct {
	Point           PointSummary      `json:"point"`
	Requester       *RequesterSummary `json:"requester"`
	Tag             TagSummary        `json:"tag"`
	Status          string            `json:"status"`
	Evidence        json.RawMessage   `json:"evidence"`
	VerifiedBy      *string           `json:"verified_by"`
	VerifiedAt      *time.Time        `json:"verified_at"`
	RejectionReason string            `json:"rejection_reason"`
	CreatedAt       time.Time         `json:"created_at"`
}

type tagRequestInput struct {
	TagID    string        `json:"tag_id"`
	Evidence evidenceInput `json:"evidence"`
}

type evidenceInput struct {
	URL     string `json:"url"`
	Comment string `json:"comment"`
}

type rejectInput struct {
	Reason string `json:"reason"`
}
