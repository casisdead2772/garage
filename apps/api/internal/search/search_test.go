package search

import (
	"encoding/base64"
	"testing"
)

func TestNormalizeSearchQuery(t *testing.T) {
	query := normalizeSearchQuery("  BMW, ремонт РУЛЕВОЙ рейки; БМВ Mercedes ")
	expected := "bmw ремонт рулевой реек bmw mercedes"
	if query != expected {
		t.Fatalf("normalizeSearchQuery() = %q, want %q", query, expected)
	}
}

func TestListCursorRoundTrip(t *testing.T) {
	query := Query{Text: "BMW", Categories: []string{"car_repair"}}
	filterHash, err := query.filterHash()
	if err != nil {
		t.Fatal(err)
	}
	original := Cursor{
		Version: CursorVersion, FilterHash: filterHash, Rank: 125.5, DistanceMeters: 42,
		VerificationRank: 1, CompletenessRank: 4, ID: "7ab32609-0ddf-45cb-b502-6f701058451b",
	}
	encoded, err := EncodeCursor(original)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base64.RawURLEncoding.DecodeString(encoded); err != nil {
		t.Fatalf("cursor is not base64url: %v", err)
	}
	decoded, err := decodeCursor(encoded, filterHash)
	if err != nil {
		t.Fatal(err)
	}
	if *decoded != original {
		t.Fatalf("decoded cursor = %+v, want %+v", *decoded, original)
	}
	makeHash, err := (Query{Text: "BMW", Categories: []string{"car_repair"}, Makes: []string{"bmw"}}).filterHash()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeCursor(encoded, makeHash); err == nil {
		t.Fatal("cursor must be rejected for different vehicle makes")
	}
	otherHash, err := (Query{Text: "Audi"}).filterHash()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeCursor(encoded, otherHash); err == nil {
		t.Fatal("cursor must be rejected for different filters")
	}
	legacy := original
	legacy.Version = 1
	legacyEncoded, err := EncodeCursor(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeCursor(legacyEncoded, filterHash); err == nil {
		t.Fatal("version 1 cursor must be rejected")
	}
}

func TestListCursorBindsGeoFilters(t *testing.T) {
	query := Query{Radius: &RadiusFilter{Latitude: 53.9, Longitude: 27.55, RadiusMeters: 3000}}
	filterHash, err := query.filterHash()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := EncodeCursor(Cursor{
		Version: CursorVersion, FilterHash: filterHash, Rank: 1, DistanceMeters: 42,
		VerificationRank: 1, CompletenessRank: 4, ID: "7ab32609-0ddf-45cb-b502-6f701058451b",
	})
	if err != nil {
		t.Fatal(err)
	}

	sameHash, err := (Query{Radius: &RadiusFilter{Latitude: 53.9, Longitude: 27.55, RadiusMeters: 3000}}).filterHash()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeCursor(encoded, sameHash); err != nil {
		t.Fatalf("cursor with unchanged geo filters was rejected: %v", err)
	}

	for name, changed := range map[string]Query{
		"latitude":  {Radius: &RadiusFilter{Latitude: 53.91, Longitude: 27.55, RadiusMeters: 3000}},
		"longitude": {Radius: &RadiusFilter{Latitude: 53.9, Longitude: 27.56, RadiusMeters: 3000}},
		"radius":    {Radius: &RadiusFilter{Latitude: 53.9, Longitude: 27.55, RadiusMeters: 4000}},
		"no geo":    {},
	} {
		t.Run(name, func(t *testing.T) {
			changedHash, err := changed.filterHash()
			if err != nil {
				t.Fatal(err)
			}
			if changedHash == filterHash {
				t.Fatal("changed geo filters produced the original hash")
			}
			if _, err := decodeCursor(encoded, changedHash); err == nil {
				t.Fatal("cursor must be rejected for changed geo filters")
			}
		})
	}
}
