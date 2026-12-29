package search_test

import (
	"context"
	"slices"
	"testing"

	"pasat/apps/api/internal/search"
)

func TestFreeTimeRaisesServicesWithinPage(t *testing.T) {
	pool, service := newQualityService(t)
	numbers := loadMockServices(t, pool)
	pages := func() [][]int {
		var result [][]int
		cursor := ""
		for {
			page, err := service.List(context.Background(), search.Query{Text: "шиномонтаж", Limit: 2, RawCursor: cursor, Weights: searchWeights()})
			if err != nil {
				t.Fatal(err)
			}
			var found []int
			for _, item := range page.Items {
				found = append(found, numbers[item.ID])
			}
			result = append(result, found)
			if page.NextCursor == nil {
				return result
			}
			cursor = *page.NextCursor
		}
	}
	before := pages()
	if len(before) != 2 || len(before[0]) != 2 || len(before[1]) != 2 {
		t.Fatalf("pages = %v, want two of two services", before)
	}
	// The second service of each page is free sooner than the first one.
	addFreeTime(t, pool, service, numbers, map[int]int{before[0][0]: 9, before[0][1]: 0, before[1][1]: 1})
	after := pages()
	for index := range before {
		want := slices.Clone(before[index])
		slices.Reverse(want)
		if !slices.Equal(after[index], want) {
			t.Errorf("page %d = %v, want %v: free time changes the order only within a page", index+1, after[index], want)
		}
	}
}

func TestApproximateLocationHasNoDistance(t *testing.T) {
	pool, service := newQualityService(t)
	numbers := loadMockServices(t, pool)
	if _, err := pool.Exec(context.Background(), `
		UPDATE auto_service_points SET quality_flags = '{approximate_location}'
		WHERE id = (SELECT auto_service_point_id FROM auto_service_point_sources WHERE source = 'dev-mock' AND external_id = '12')`); err != nil {
		t.Fatal(err)
	}
	page, err := service.List(context.Background(), search.Query{
		Text: "шиномонтаж рядом", Limit: 50, Weights: searchWeights(),
		Radius: &search.RadiusFilter{Latitude: 52.23, Longitude: 21.01, RadiusMeters: 50000},
	})
	if err != nil {
		t.Fatal(err)
	}
	for index, item := range page.Items {
		approximate := numbers[item.ID] == 12
		if approximate != (item.DistanceMeters == nil) {
			t.Errorf("service %d: distance %v", numbers[item.ID], item.DistanceMeters)
		}
		if approximate && index != len(page.Items)-1 {
			t.Errorf("a service without an exact place is number %d of those nearby", index+1)
		}
	}
}
