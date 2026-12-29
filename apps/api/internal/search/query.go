package search

type RadiusFilter struct {
	Latitude     float64
	Longitude    float64
	RadiusMeters float64
}

// Bounds is the part of the map the customer looks at.
type Bounds struct {
	South float64 `json:"south"`
	West  float64 `json:"west"`
	North float64 `json:"north"`
	East  float64 `json:"east"`
}

// Orders of results. The default one is by relevance and quality.
const (
	SortDistance = "distance"
	SortSoon     = "soon"
)

// Days for FreeOn besides a date. They are local for every service.
const (
	DayToday    = "today"
	DayTomorrow = "tomorrow"
)

// Query is a search request: the text as typed and the filters chosen in the interface.
type Query struct {
	Text              string
	Categories        []string
	Tags              []string
	Makes             []string
	PriceCategory     string
	HasPhone          bool
	HasWebsite        bool
	HasAddress        bool
	ExcludeDuplicates bool
	OpenNow           bool
	// Bookable leaves only services that accept bookings online.
	Bookable bool
	// IDs limits the search to these services, for the list of favourites.
	IDs    []string
	Radius *RadiusFilter
	Area   *Bounds
	// FreeOn asks for free time on a day: DayToday, DayTomorrow or a date as YYYY-MM-DD.
	FreeOn string
	Sort   string
	// CarMake is the make of the customer's car as free text. It raises matching services and hides nothing.
	CarMake    string
	Limit      int
	RawCursor  string
	Cursor     *Cursor
	FilterHash string
	Weights    Weights
}

// Hours conditions recognised in the text.
const (
	HoursNow      = "now"
	HoursToday    = "today"
	HoursTomorrow = "tomorrow"
	HoursSaturday = "saturday"
	HoursSunday   = "sunday"
	HoursWeekend  = "weekend"
	HoursNight    = "night"
	HoursAlways   = "always"
)

// TagGroup is one recognised work or make. Any of its tags satisfies the condition: an ambiguous
// word such as "то" has several.
type TagGroup struct {
	TagIDs []string
	// Categories of services that do the work by definition.
	Categories []string
	// Offer is a tsquery for names of offers without a work tag.
	Offer string
	// Mention is a tsquery for services that only name the work or the make in their text.
	Mention string
}

type AreaGroup struct {
	Areas []RadiusFilter
	// Mention is a tsquery for services that name the area themselves.
	Mention string
}

// SoonTime is the first free time of a service in minutes since the epoch.
type SoonTime struct {
	ID      string
	Minutes int64
}

// Plan is the understood text. All conditions are required together, except Name: a service whose
// name contains the whole query is always a result.
type Plan struct {
	Works      []TagGroup
	Makes      []TagGroup
	Areas      []AreaGroup
	Categories []string
	Words      []string // tsquery expressions
	Hours      []string
	// Today asks for free time today. FreeIDs are the services that have it, found by the service
	// before the search; nil means that they are not known yet.
	Today   bool
	FreeIDs []string
	// FreeOnIDs are the services with free time on the day chosen in the interface; nil means any.
	FreeOnIDs []string
	// Soon are the services with free time and its start, for SortSoon.
	Soon        []SoonTime
	PhoneSuffix string
	Name        string
	Cheap       bool
	Near        bool
	// CarMakeID raises services that work with the customer's car.
	CarMakeID string
	// Nothing is set for a text without a single searchable word.
	Nothing bool
}

// HasText reports whether the plan selects services by anything typed.
func (p Plan) HasText() bool {
	return len(p.Works)+len(p.Makes)+len(p.Areas)+len(p.Categories)+len(p.Words) > 0 || p.PhoneSuffix != "" || p.Name != ""
}

// Weights come from the configuration and scale the parts of the relevance. Quality orders equally relevant services.
type Weights struct {
	Name        float64
	VehicleMake float64
	Work        float64
	Text        float64
	Quality     QualityWeights
}
