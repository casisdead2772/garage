package postgres

import (
	"reflect"
	"strings"
	"testing"

	"pasat/apps/api/internal/search"
)

func TestConditionsSeparateWorksAndVehicleMakes(t *testing.T) {
	query := search.Query{Tags: []string{"wheel-alignment", "body-repair"}, Makes: []string{"bmw", "audi"}}
	whereConditions, args := conditions(query, false)
	if len(whereConditions) != 3 || !strings.Contains(whereConditions[1], "t.kind IN ('specialization', 'vehicle_make')") || !strings.Contains(whereConditions[2], "t.kind = 'vehicle_make'") {
		t.Fatalf("work and make filters must compose by AND: %#v", whereConditions)
	}
	if !strings.Contains(whereConditions[1], "$1::text[]") || !strings.Contains(whereConditions[2], "$2::text[]") || !reflect.DeepEqual(args, []any{query.Tags, query.Makes}) {
		t.Fatalf("unexpected facet placeholders/args: %#v %#v", whereConditions, args)
	}
}

func TestFiltersConditionsComposeForCountAndList(t *testing.T) {
	t.Parallel()
	query := search.Query{
		Tags:          []string{"diagnostics"},
		PriceCategory: "premium",
		OpenNow:       true,
		Radius:        &search.RadiusFilter{Latitude: 53.9, Longitude: 27.5, RadiusMeters: 3000},
		RawCursor:     "00000000-0000-0000-0000-000000000001",
	}

	countConditions, countArgs := conditions(query, false)
	listConditions, listArgs := conditions(query, true)
	if len(countConditions) != 5 {
		t.Fatalf("count conditions = %#v, want active, tag, price, open_now and geo", countConditions)
	}
	if !strings.Contains(countConditions[1], "t.slug = ANY($1::text[])") {
		t.Fatalf("tag condition has unexpected placeholder: %s", countConditions[1])
	}
	if countConditions[2] != "s.price_category = $2" {
		t.Fatalf("price condition = %q, want s.price_category = $2", countConditions[2])
	}
	if countConditions[3] != openNowCondition {
		t.Fatalf("open_now condition = %q, want %q", countConditions[3], openNowCondition)
	}
	if !strings.Contains(countConditions[4], "ST_MakePoint($3, $4)") || !strings.Contains(countConditions[4], "geography, $5)") {
		t.Fatalf("geo condition has unexpected placeholders: %s", countConditions[4])
	}

	expectedCountArgs := []any{query.Tags, "premium", 27.5, 53.9, 3000.0}
	if !reflect.DeepEqual(countArgs, expectedCountArgs) {
		t.Fatalf("count args = %#v, want %#v", countArgs, expectedCountArgs)
	}
	if len(listConditions) != 6 || !reflect.DeepEqual(listConditions[:5], countConditions) {
		t.Fatalf("list conditions do not extend count conditions with only cursor: %#v", listConditions)
	}
	if listConditions[5] != "s.id > $6::uuid" {
		t.Fatalf("cursor condition = %q, want s.id > $6::uuid", listConditions[5])
	}
	expectedListArgs := append(expectedCountArgs, query.RawCursor)
	if !reflect.DeepEqual(listArgs, expectedListArgs) {
		t.Fatalf("list args = %#v, want %#v", listArgs, expectedListArgs)
	}
}

func TestDisabledOpenNowAddsNoCondition(t *testing.T) {
	t.Parallel()
	whereConditions, args := conditions(search.Query{OpenNow: false}, false)
	if !reflect.DeepEqual(whereConditions, []string{"s.is_active"}) || len(args) != 0 {
		t.Fatalf("disabled open_now conditions/args = %#v/%#v, want only active/no args", whereConditions, args)
	}
}
