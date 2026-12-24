package serviceoffers

import (
	"testing"
	"time"
)

func amount(value int64) *int64 {
	return &value
}

func validOfferInput() OfferInput {
	return OfferInput{
		WorkID: "123e4567-e89b-42d3-a456-426614174000",
		Name:   "  Замена   тормозных колодок  ", Description: " Передняя ось ",
		DurationMinutes: 90, PriceKind: "range", PriceMinor: amount(12050), PriceToMinor: amount(18000),
		Currency: "pln", PriceIncludes: "labor", PriceConditions: " Состояние крепежа ", IsActive: true,
	}
}

func TestOfferInputNormalize(t *testing.T) {
	input := validOfferInput()
	if err := input.normalize("PLN"); err != nil {
		t.Fatal(err)
	}
	if input.Name != "Замена тормозных колодок" || input.Description != "Передняя ось" ||
		input.Currency != "PLN" || input.PriceConditions != "Состояние крепежа" {
		t.Fatalf("unexpected normalized input: %#v", input)
	}

	validPrices := []OfferInput{
		{PriceKind: "unknown"},
		{PriceKind: "exact", PriceMinor: amount(0)},
		{PriceKind: "from", PriceMinor: amount(1)},
		{PriceKind: "range", PriceMinor: amount(1), PriceToMinor: amount(1)},
	}
	for _, price := range validPrices {
		input := validOfferInput()
		input.PriceKind, input.PriceMinor, input.PriceToMinor = price.PriceKind, price.PriceMinor, price.PriceToMinor
		if err := input.normalize("PLN"); err != nil {
			t.Errorf("valid %s price rejected: %v", input.PriceKind, err)
		}
	}

	invalidPrices := []OfferInput{
		{PriceKind: "unknown", PriceMinor: amount(1)},
		{PriceKind: "exact"},
		{PriceKind: "from", PriceMinor: amount(1), PriceToMinor: amount(2)},
		{PriceKind: "range", PriceMinor: amount(2), PriceToMinor: amount(1)},
		{PriceKind: "market", PriceMinor: amount(1)},
		{PriceKind: "exact", PriceMinor: amount(-1)},
	}
	for _, price := range invalidPrices {
		input := validOfferInput()
		input.PriceKind, input.PriceMinor, input.PriceToMinor = price.PriceKind, price.PriceMinor, price.PriceToMinor
		if err := input.normalize("PLN"); err == nil {
			t.Errorf("invalid price accepted: %#v", price)
		}
	}
}

func TestOfferInputUsesConfiguredCurrency(t *testing.T) {
	input := validOfferInput()
	input.Currency = ""
	if err := input.normalize("EUR"); err != nil {
		t.Fatal(err)
	}
	if input.Currency != "EUR" {
		t.Fatalf("currency = %q, want EUR", input.Currency)
	}
}

func TestOfferInputRequiresWorkUUID(t *testing.T) {
	for _, workID := range []string{"", "brake-pad-replacement", "not-a-uuid"} {
		input := validOfferInput()
		input.WorkID = workID
		if err := input.normalize("PLN"); err == nil {
			t.Errorf("invalid work_id %q accepted", workID)
		}
	}
}

func TestReplacementPriceMetadata(t *testing.T) {
	now := time.Now()
	current := Offer{
		PriceKind: "unknown", PriceMinor: nil, PriceToMinor: nil, Currency: "PLN",
		PriceIncludes: "labor", PriceUpdatedAt: &now, PriceSourceType: "local_document",
		PriceSourceRetrievedAt: &now, PriceSourceAttribution: "Diagnostic card",
		PriceSourceSHA256: make([]byte, 32),
	}
	input := validOfferInput()
	if err := input.normalize("PLN"); err != nil {
		t.Fatal(err)
	}
	current.PriceConditions = input.PriceConditions
	input.PriceKind, input.PriceMinor, input.PriceToMinor = "unknown", nil, nil
	metadata := replacementPriceMetadata("user-id", input, current)
	if metadata.sourceType != "local_document" || metadata.retrievedAt != &now || metadata.updatedAt != &now || len(metadata.sha256) != 32 {
		t.Fatalf("metadata-only unknown-price update reset provenance: %#v", metadata)
	}

	input.PriceKind, input.PriceMinor = "exact", amount(1)
	metadata = replacementPriceMetadata("user-id", input, current)
	if metadata.sourceType != "owner" || metadata.retrievedAt != nil || metadata.attribution != "" || metadata.sha256 != nil || metadata.updatedAt == nil {
		t.Fatalf("manual price change did not reset provenance to owner: %#v", metadata)
	}
}

func TestOfferPriceMetadataComparison(t *testing.T) {
	input := validOfferInput()
	if err := input.normalize("PLN"); err != nil {
		t.Fatal(err)
	}
	offer := Offer{
		PriceKind: input.PriceKind, PriceMinor: input.PriceMinor, PriceToMinor: input.PriceToMinor,
		Currency: "PLN", PriceIncludes: input.PriceIncludes, PriceConditions: input.PriceConditions,
	}
	if !input.hasSamePrice(offer) {
		t.Fatal("identical price must preserve its metadata")
	}
	input.PriceConditions = "Новые условия"
	if input.hasSamePrice(offer) {
		t.Fatal("changed price conditions must refresh metadata")
	}
}
