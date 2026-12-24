package serviceprofile

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNormalizePhone(t *testing.T) {
	t.Parallel()
	valid := map[string]string{
		"+48501234567":       "+48501234567",
		"+48 501 234 567":    "+48501234567",
		"0048 501 234 567":   "+48501234567",
		" +1.202.555.01.23 ": "+12025550123",
	}
	for input, expected := range valid {
		actual, err := normalizePhone(input)
		if err != nil {
			t.Errorf("normalizePhone(%q) returned error: %v", input, err)
		} else if actual != expected {
			t.Errorf("normalizePhone(%q) = %q, want %q", input, actual, expected)
		}
	}
	for _, input := range []string{"", "501234567", "+012345678", "+48501abc", "+4850123456789012", "++48501234567"} {
		if _, err := normalizePhone(input); err == nil {
			t.Errorf("normalizePhone(%q) unexpectedly succeeded", input)
		}
	}
}

func TestNormalizeHTTPURL(t *testing.T) {
	t.Parallel()
	valid := map[string]string{
		"HTTPS://Example.COM:443/docs": "https://example.com/docs",
		"http://Example.com:80":        "http://example.com",
		"https://example.com/a?b=c#d":  "https://example.com/a?b=c#d",
	}
	for input, expected := range valid {
		actual, err := normalizeHTTPURL(input, maxWebsiteLength)
		if err != nil {
			t.Errorf("normalizeHTTPURL(%q) returned error: %v", input, err)
		} else if actual != expected {
			t.Errorf("normalizeHTTPURL(%q) = %q, want %q", input, actual, expected)
		}
	}
	for _, input := range []string{
		"", "example.com", "ftp://example.com", "https:///path", "https://user:pass@example.com",
		"https://exa mple.com", "javascript:alert(1)", "https://example.com:bad/",
	} {
		if _, err := normalizeHTTPURL(input, maxWebsiteLength); err == nil {
			t.Errorf("normalizeHTTPURL(%q) unexpectedly succeeded", input)
		}
	}
}

func TestNullableStringTracksPresenceAndNull(t *testing.T) {
	t.Parallel()
	var input updatePointInput
	if err := json.Unmarshal([]byte(`{"phone":null}`), &input); err != nil {
		t.Fatal(err)
	}
	if !input.Phone.Set || input.Phone.Value != nil {
		t.Fatalf("phone presence/null not preserved: %#v", input.Phone)
	}
	if input.Website.Set {
		t.Fatal("omitted website was marked as set")
	}
}

func TestParseExpectedUpdatedAt(t *testing.T) {
	t.Parallel()
	expected := time.Date(2026, 12, 13, 12, 34, 56, 123456000, time.UTC)
	actual, err := parseExpectedUpdatedAt("2026-12-13T12:34:56.123456Z")
	if err != nil {
		t.Fatal(err)
	}
	if !actual.Equal(expected) {
		t.Fatalf("parsed updated_at = %s, want %s", actual, expected)
	}
	for _, invalid := range []string{"", "not-a-time", "2026-12-13"} {
		if _, err := parseExpectedUpdatedAt(invalid); err == nil {
			t.Fatalf("parseExpectedUpdatedAt(%q) unexpectedly succeeded", invalid)
		}
	}
}

func TestAdminUpdatePointInputNormalizesOnlyProvidedFields(t *testing.T) {
	t.Parallel()
	name := "  Normalized service  "
	nameRU := "  Название сервиса  "
	brand := "  Brand  "
	category := " car_wash "
	phone := "+48 501 112 233"
	website := "HTTPS://Example.COM:443/docs"
	priceCategory := " premium "
	input := adminUpdatePointInput{
		Name: nullableString{Set: true, Value: &name}, NameRU: nullableString{Set: true, Value: &nameRU},
		Category: nullableString{Set: true, Value: &category}, Brand: nullableString{Set: true, Value: &brand},
		Phone: nullableString{Set: true, Value: &phone}, Website: nullableString{Set: true, Value: &website},
		PriceCategory: nullableString{Set: true, Value: &priceCategory},
	}
	if err := input.normalize(); err != nil {
		t.Fatal(err)
	}
	if *input.Name.Value != "Normalized service" || *input.NameRU.Value != "Название сервиса" ||
		*input.Category.Value != "car_wash" || *input.Brand.Value != "Brand" ||
		*input.Phone.Value != "+48501112233" || *input.Website.Value != "https://example.com/docs" ||
		*input.PriceCategory.Value != "premium" {
		t.Fatalf("unexpected normalized admin patch: %#v", input)
	}
	if input.OpeningHours.Set || input.Description.Set {
		t.Fatal("omitted admin fields were marked as set")
	}
}

func TestAdminUpdatePointInputRejectsInvalidFields(t *testing.T) {
	t.Parallel()
	blank := "   "
	invalidCategory := "unknown"
	invalidPrice := "luxury"
	invalidPhone := "291112233"
	description := "valid"
	validDescription := nullableString{Set: true, Value: &description}
	for name, input := range map[string]adminUpdatePointInput{
		"empty patch":      {},
		"blank name":       {Name: nullableString{Set: true, Value: &blank}},
		"null name":        {Name: nullableString{Set: true}},
		"null category":    {Category: nullableString{Set: true}, Description: validDescription},
		"unknown category": {Category: nullableString{Set: true, Value: &invalidCategory}},
		"unknown price":    {PriceCategory: nullableString{Set: true, Value: &invalidPrice}},
		"invalid phone":    {Phone: nullableString{Set: true, Value: &invalidPhone}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := input.normalize(); err == nil {
				t.Fatal("invalid admin patch unexpectedly succeeded")
			}
		})
	}
}

func TestAdminUpdatePointInputClearsNullableFields(t *testing.T) {
	t.Parallel()
	blank := "  "
	input := adminUpdatePointInput{
		NameRU: nullableString{Set: true}, Brand: nullableString{Set: true, Value: &blank},
		PriceCategory: nullableString{Set: true},
	}
	if err := input.normalize(); err != nil {
		t.Fatal(err)
	}
	if input.NameRU.Value != nil || input.Brand.Value != nil || input.PriceCategory.Value != nil {
		t.Fatalf("nullable fields were not cleared: %#v", input)
	}
}

func TestUpdatePointInputNormalizesOnlyProvidedFields(t *testing.T) {
	t.Parallel()
	description := "  Описание сервиса  "
	input := updatePointInput{Description: nullableString{Set: true, Value: &description}}
	if err := input.normalize(); err != nil {
		t.Fatal(err)
	}
	if input.Description.Value == nil || *input.Description.Value != "Описание сервиса" {
		t.Fatalf("unexpected description: %#v", input.Description.Value)
	}
	if input.Phone.Set || input.Website.Set || input.OpeningHours.Set {
		t.Fatal("omitted fields were marked as set")
	}
	if err := (&updatePointInput{}).normalize(); err == nil {
		t.Fatal("empty patch unexpectedly succeeded")
	}
}
