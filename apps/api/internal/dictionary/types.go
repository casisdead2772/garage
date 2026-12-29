// Package dictionary owns the reference list of vehicle makes and works with their search aliases,
// and the city areas known to the search.
package dictionary

const (
	KindWork = "specialization"
	KindMake = "vehicle_make"
)

type Alias struct {
	ID     string `json:"id"`
	Alias  string `json:"alias"`
	Locale string `json:"locale"`
}

type Tag struct {
	ID                    string
	Kind                  string
	Slug                  string
	NameRU                string
	Level                 *string
	WorkGroup             *string
	SortOrder             int
	DefaultIntervalKM     *int
	DefaultIntervalMonths *int
	// ServiceCategory is set when every service of the category does this work.
	ServiceCategory string
	ServicesCount   int
	Aliases         []Alias
}

type Area struct {
	Slug         string
	Name         string
	NameRU       string
	Aliases      []string
	Latitude     float64
	Longitude    float64
	RadiusMeters float64
}

// Snapshot is immutable once loaded: callers may keep data derived from it as long as the pointer stays the same.
type Snapshot struct {
	Works []*Tag
	Makes []*Tag
	Areas []*Area
}

type makeResponse struct {
	ID            string   `json:"id"`
	Slug          string   `json:"slug"`
	NameRU        string   `json:"name_ru"`
	SortOrder     int      `json:"sort_order"`
	ServicesCount int      `json:"services_count"`
	Aliases       []string `json:"aliases"`
}

type workResponse struct {
	makeResponse
	Level                 *string `json:"level"`
	WorkGroup             *string `json:"work_group"`
	DefaultIntervalKM     *int    `json:"default_interval_km"`
	DefaultIntervalMonths *int    `json:"default_interval_months"`
}

type adminTagResponse struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	Slug      string  `json:"slug"`
	NameRU    string  `json:"name_ru"`
	WorkGroup *string `json:"work_group"`
	Aliases   []Alias `json:"aliases"`
}

type aliasInput struct {
	Alias  string `json:"alias"`
	Locale string `json:"locale"`
}

type listResponse[T any] struct {
	Items []T `json:"items"`
}
