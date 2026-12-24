package postgres

import (
	"strings"
	"testing"

	"pasat/apps/api/internal/search"
)

func TestScoredPointsQueryUsesConfiguredWeights(t *testing.T) {
	query := search.Query{Text: "BMW ремонт", Weights: search.Weights{Name: 10, VehicleMake: 60, Work: 30, Text: 0}}
	querySQL, _ := scoredPointsQuery(query)
	for _, expected := range []string{"10 * ts_rank_cd", "60 * ts_rank_cd", "30 * ts_rank_cd"} {
		if !strings.Contains(querySQL, expected) {
			t.Fatalf("ranked query does not contain %q", expected)
		}
	}
	if count := strings.Count(querySQL, "ts_rank_cd(("); count != 3 {
		t.Fatalf("ranking terms = %d, want 3", count)
	}
	if !strings.Contains(querySQL, "to_tsvector('polish'") || !strings.Contains(querySQL, "websearch_to_tsquery('polish'") {
		t.Fatal("default Polish search configuration is not used")
	}
	customSQL, _ := scoredPointsQueryWithLanguage(query, "simple")
	if !strings.Contains(customSQL, "to_tsvector('simple'") || strings.Contains(customSQL, "'polish'") {
		t.Fatal("configured search language is not used")
	}
}

func TestLikePatternEscapesWildcards(t *testing.T) {
	pattern := likePattern(`100%\_BMW`)
	expected := `%100\%\\\_BMW%`
	if pattern != expected {
		t.Fatalf("likePattern() = %q, want %q", pattern, expected)
	}
}

func TestResultDistance(t *testing.T) {
	t.Parallel()
	if distance := resultDistance(123.45, false); distance != nil {
		t.Fatalf("distance without geoposition = %v, want nil", *distance)
	}
	distance := resultDistance(123.45, true)
	if distance == nil || *distance != 123.45 {
		t.Fatalf("distance with geoposition = %v, want 123.45", distance)
	}
}
