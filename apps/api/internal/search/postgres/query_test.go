package postgres

import (
	"strings"
	"testing"
	"time"

	"pasat/apps/api/internal/search"
)

func TestFilterConditionsSeparateWorksAndVehicleMakes(t *testing.T) {
	args := &arguments{}
	conditions := filterConditions(search.Query{Tags: []string{"wheel-alignment", "body-repair"}, Makes: []string{"bmw", "audi"}}, search.Plan{}, args)
	if len(conditions) != 2 || !strings.Contains(conditions[0], "t.kind IN ('specialization', 'vehicle_make')") || !strings.Contains(conditions[1], "t.kind IN ('vehicle_make')") {
		t.Fatalf("work and make filters must compose by AND: %#v", conditions)
	}
	if !strings.Contains(conditions[0], "$1::text[]") || !strings.Contains(conditions[1], "$2::text[]") || len(args.values) != 2 {
		t.Fatalf("unexpected placeholders: %#v %#v", conditions, args.values)
	}
}

func TestNoFiltersAddNoConditions(t *testing.T) {
	args := &arguments{}
	if conditions := filterConditions(search.Query{}, search.Plan{}, args); len(conditions) != 0 || len(args.values) != 0 {
		t.Fatalf("conditions/args = %#v/%#v, want none", conditions, args.values)
	}
}

func TestScoreUsesConfiguredWeights(t *testing.T) {
	query := search.Query{Weights: search.Weights{Name: 1, VehicleMake: 60, Work: 30, Text: 0}}
	plan := search.Plan{
		Works: []search.TagGroup{{TagIDs: []string{}, Offer: "a", Mention: "a"}},
		Makes: []search.TagGroup{{TagIDs: []string{}, Mention: "b"}},
	}
	sql, _ := scoredPoints(query, plan, time.Now())
	for _, expected := range []string{"300 * COALESCE(work_0.fit, 0)", "240 * COALESCE(make_0.fit, 0)"} {
		if !strings.Contains(sql, expected) {
			t.Fatalf("score does not contain %q:\n%s", expected, sql)
		}
	}
}

func TestResultDistance(t *testing.T) {
	t.Parallel()
	if distance := resultDistance(123.45, false, nil); distance != nil {
		t.Fatalf("distance without geoposition = %v, want nil", *distance)
	}
	if distance := resultDistance(123.45, true, []string{"approximate_location"}); distance != nil {
		t.Fatalf("distance to the centre of a city = %v, want nil", *distance)
	}
	distance := resultDistance(123.45, true, []string{"possible_duplicate"})
	if distance == nil || *distance != 123.45 {
		t.Fatalf("distance with geoposition = %v, want 123.45", distance)
	}
}
