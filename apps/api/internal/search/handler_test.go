package search

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestParseFiltersPriceCategoryAndOpenNow(t *testing.T) {
	t.Parallel()
	for _, priceCategory := range []string{"economy", "medium", "premium"} {
		t.Run(priceCategory, func(t *testing.T) {
			query, err := parseQuery(newFiltersContext("price_category="+priceCategory+"&open_now=true"), Weights{})
			if err != nil {
				t.Fatal(err)
			}
			if query.PriceCategory != priceCategory || !query.OpenNow {
				t.Fatalf("parsed price_category/open_now = %q/%v, want %q/true", query.PriceCategory, query.OpenNow, priceCategory)
			}
		})
	}

	query, err := parseQuery(newFiltersContext("open_now=false"), Weights{})
	if err != nil {
		t.Fatal(err)
	}
	if query.OpenNow {
		t.Fatal("open_now=false unexpectedly enabled the filter")
	}
}

func TestParseFiltersRejectsInvalidPriceCategoryAndOpenNow(t *testing.T) {
	t.Parallel()
	for name, rawQuery := range map[string]string{
		"unknown price":     "price_category=luxury",
		"uppercase price":   "price_category=ECONOMY",
		"multiple values":   "price_category=economy,medium",
		"repeated values":   "price_category=economy&price_category=premium",
		"invalid open flag": "open_now=perhaps",
		"three area edges":  "area=52,20,53",
		"area upside down":  "area=53,20,52,21",
		"unknown day":       "free_on=someday",
		"unknown order":     "sort=price",
		"distance to what":  "sort=distance",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseQuery(newFiltersContext(rawQuery), Weights{}); err == nil {
				t.Fatalf("parseQuery(%q) unexpectedly succeeded", rawQuery)
			}
		})
	}
}

func TestParseFiltersSeparatesWorksAndVehicleMakes(t *testing.T) {
	query, err := parseQuery(newFiltersContext("tag=wheel-alignment,body-repair&tag=wheel-alignment&make=bmw,audi&make=bmw"), Weights{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(query.Tags, []string{"wheel-alignment", "body-repair"}) || !reflect.DeepEqual(query.Makes, []string{"bmw", "audi"}) {
		t.Fatalf("parsed tags/makes = %#v/%#v", query.Tags, query.Makes)
	}
}

func newFiltersContext(rawQuery string) echo.Context {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auto-service-points?"+rawQuery, nil)
	return e.NewContext(req, httptest.NewRecorder())
}
