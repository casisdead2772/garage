package postgres

import (
	"fmt"
	"strings"

	"pasat/apps/api/internal/search"
)

// qualitySignal is one reason to prefer a service among equally relevant ones.
type qualitySignal struct {
	name   string
	weight func(search.QualityWeights) float64
	// value is an SQL expression from 0 to 1 about the point s.
	value func(qualityInput) string
}

type qualityInput struct {
	// distance is the SQL distance in metres, empty when the place of the customer is unknown.
	distance string
	// day numbers the day of the search. The cursor keeps the moment, so all pages share it.
	day int64
}

// qualitySignals are computed by the query. Free time is added later by the search service,
// because the calendar is not known here.
var qualitySignals = []qualitySignal{
	{
		name:   "distance",
		weight: func(w search.QualityWeights) float64 { return w.Distance },
		value: func(input qualityInput) string {
			if input.distance == "" {
				return "0"
			}
			return closeness(input.distance)
		},
	},
	{
		name:   "open now",
		weight: func(w search.QualityWeights) float64 { return w.OpenNow },
		value:  func(qualityInput) string { return "(" + openNow + ")::integer" },
	},
	{
		name:   "verified",
		weight: func(w search.QualityWeights) float64 { return w.Verified },
		value:  func(qualityInput) string { return "(s.verification_status = 'verified')::integer" },
	},
	{
		name:   "complete card",
		weight: func(w search.QualityWeights) float64 { return w.CompleteCard },
		value: func(qualityInput) string {
			return `(
				(COALESCE(s.phone_normalized, s.phone, '') <> '')::integer + (COALESCE(s.website, '') <> '')::integer
				+ (COALESCE(s.address, '') <> '')::integer + (COALESCE(s.description, '') <> '')::integer
				+ (COALESCE(s.image_url, '') <> '')::integer
				+ (EXISTS (SELECT 1 FROM auto_service_point_opening_hours oh WHERE oh.point_id = s.id))::integer
			) / 6.0`
		},
	},
	{
		// Similar services take turns: the number of a service looks random, but is the same all day.
		name:   "rotation",
		weight: func(w search.QualityWeights) float64 { return w.Rotation },
		value: func(input qualityInput) string {
			return fmt.Sprintf("(hashtextextended(s.id::text, %d) & 1048575) / 1048575.0", input.day)
		},
	},
}

// closeness falls from 1 at the place of the customer to a half at three kilometres. The
// coordinates of an approximate card are only the centre of the city.
func closeness(distance string) string {
	return fmt.Sprintf("CASE WHEN %s THEN 0 ELSE 1 / (1 + %s / 3000) END", approximateLocation, distance)
}

// qualityScore is below one in total. Every value is clamped, so a mistake in one signal cannot
// break the order by relevance.
func qualityScore(weights search.QualityWeights, input qualityInput) string {
	terms := []string{"0"}
	for _, signal := range qualitySignals {
		if share := weights.Share(signal.weight(weights)); share > 0 {
			terms = append(terms, fmt.Sprintf("%g * LEAST(1, GREATEST(0, COALESCE((%s)::float8, 0)))", share, signal.value(input)))
		}
	}
	return strings.Join(terms, "\n\t\t\t\t+ ")
}
