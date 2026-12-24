package openinghours

import (
	"errors"
	"testing"
)

func timePtr(value string) *string { return &value }

func openRule(weekday int, opens, closes string) Rule {
	return Rule{Weekday: weekday, OpensAt: timePtr(opens), ClosesAt: timePtr(closes)}
}

func fullWeek() []Rule {
	rules := make([]Rule, 0, 7)
	for weekday := range 7 {
		rules = append(rules, openRule(weekday, "00:00", "00:00"))
	}
	return rules
}

func TestCanonicalAndRawFallback(t *testing.T) {
	t.Parallel()
	rules, err := NormalizeWeek([]Rule{
		openRule(0, "09:00", "12:00"), openRule(0, "12:00", "17:00"),
		openRule(1, "22:00", "02:00"), openRule(2, "09:00", "17:00"),
		{Weekday: 3, IsClosed: true}, openRule(4, "00:00", "00:00"),
		openRule(5, "10:00", "18:00"), openRule(6, "12:00", "20:00"),
	})
	if err != nil {
		t.Fatal(err)
	}
	expected := "Mo: 09:00-12:00, 12:00-17:00; Tu: 22:00-00:00; We: 00:00-02:00, 09:00-17:00; Th: closed; Fr: 00:00-00:00; Sa: 10:00-18:00; Su: 12:00-20:00"
	if actual := Canonical(rules); actual != expected {
		t.Fatalf("Canonical() = %q, want %q", actual, expected)
	}
	if actual := Display("raw OSM hours", nil); actual != "raw OSM hours" {
		t.Fatalf("raw fallback = %q", actual)
	}
	if actual := Display("legacy must not win", rules); actual != expected {
		t.Fatalf("structured display = %q", actual)
	}
}

func TestFullWeekIsTheOnly24x7Form(t *testing.T) {
	t.Parallel()
	rules, err := NormalizeWeek(fullWeek())
	if err != nil {
		t.Fatal(err)
	}
	if actual := Canonical(rules); actual != "24/7" {
		t.Fatalf("full week = %q, want 24/7", actual)
	}
	if actual := Canonical([]Rule{openRule(0, "00:00", "00:00")}); actual != "Mo: 00:00-00:00" {
		t.Fatalf("single full day unexpectedly formatted as 24/7: %q", actual)
	}
}

func TestOvernightSplitsSundayIntoMonday(t *testing.T) {
	t.Parallel()
	rules := []Rule{openRule(6, "22:00", "02:00"), openRule(0, "02:00", "00:00")}
	for weekday := 1; weekday < 6; weekday++ {
		rules = append(rules, openRule(weekday, "09:00", "17:00"))
	}
	normalized, err := NormalizeWeek(rules)
	if err != nil {
		t.Fatal(err)
	}
	if len(normalized) != 8 {
		t.Fatalf("normalized rule count = %d, want 8", len(normalized))
	}
	if *normalized[0].OpensAt != "00:00" || *normalized[0].ClosesAt != "02:00" || normalized[0].Weekday != 0 ||
		*normalized[1].OpensAt != "02:00" || *normalized[1].ClosesAt != "00:00" || normalized[1].Weekday != 0 ||
		*normalized[7].OpensAt != "22:00" || *normalized[7].ClosesAt != "00:00" || normalized[7].Weekday != 6 {
		t.Fatalf("unexpected overnight normalization: %#v", normalized)
	}
}

func TestValidationRejectsIncompleteOverlappingAndInvalidRules(t *testing.T) {
	t.Parallel()
	incomplete := []Rule{openRule(0, "09:00", "17:00")}
	if _, err := NormalizeWeek(incomplete); !errors.Is(err, ErrIncompleteWeek) {
		t.Fatalf("incomplete week error = %v", err)
	}
	overlap := fullWeek()
	overlap[2] = openRule(2, "09:00", "17:00")
	overlap = append(overlap, openRule(2, "16:00", "18:00"))
	if _, err := NormalizeWeek(overlap); !errors.Is(err, ErrOverlappingRule) {
		t.Fatalf("overlap error = %v", err)
	}
	closedWithOpen := fullWeek()
	closedWithOpen = append(closedWithOpen, Rule{Weekday: 3, IsClosed: true})
	if _, err := NormalizeWeek(closedWithOpen); !errors.Is(err, ErrOverlappingRule) {
		t.Fatalf("closed/open overlap error = %v", err)
	}
	invalidCases := [][]Rule{
		{},
		{{Weekday: 0, IsClosed: true, OpensAt: timePtr("09:00")}},
		{openRule(-1, "09:00", "17:00")},
		{openRule(0, "09:00:30", "17:00")},
		{openRule(0, "09:00", "09:00")},
	}
	for _, rules := range invalidCases {
		if _, err := NormalizeWeek(rules); !errors.Is(err, ErrInvalidRule) {
			t.Errorf("invalid rules error = %v for %#v", err, rules)
		}
	}
}
