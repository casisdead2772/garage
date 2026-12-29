package search

import (
	"math"
	"reflect"
	"testing"
)

// A weight missing from Total would let the signals add up to more than a point of relevance.
func TestQualityTotalCountsEveryWeight(t *testing.T) {
	var weights QualityWeights
	fields := reflect.ValueOf(&weights).Elem()
	for index := range fields.NumField() {
		fields.Field(index).SetFloat(1)
	}
	if weights.Total() != float64(fields.NumField()) {
		t.Fatalf("total = %v, want %d", weights.Total(), fields.NumField())
	}
	if all := weights.Share(1) * float64(fields.NumField()); math.Abs(all-maxQuality) > 1e-9 || all >= 1 {
		t.Fatalf("all signals together = %v, want %v", all, maxQuality)
	}
	if share := (QualityWeights{}).Share(0); share != 0 {
		t.Fatalf("share without weights = %v, want 0", share)
	}
}
