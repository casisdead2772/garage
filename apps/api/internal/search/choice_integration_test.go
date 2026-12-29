package search_test

import (
	"context"
	"slices"
	"testing"

	"pasat/apps/api/internal/search"
)

func found(t *testing.T, service *search.Service, numbers map[string]int, query search.Query) []int {
	t.Helper()
	if query.Limit == 0 {
		query.Limit = 100
	}
	query.Weights = search.Weights{Name: 20, VehicleMake: 20, Work: 20, Text: 20, Quality: search.QualityWeights{Distance: 30, FreeTime: 20, OpenNow: 10, Verified: 6, CompleteCard: 4}}
	var result []int
	for {
		page, err := service.List(context.Background(), query)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range page.Items {
			result = append(result, numbers[item.ID])
		}
		if page.NextCursor == nil {
			return result
		}
		query.RawCursor = *page.NextCursor
	}
}

func TestAreaDayAndOrder(t *testing.T) {
	pool, service := newQualityService(t)
	numbers := loadMockServices(t, pool)
	addFreeTime(t, pool, service, numbers, map[int]int{3: 2, 8: 0, 11: 1})
	service.WithFreeOnDay(func(_ context.Context, ids []string, _ int, day string) ([]string, error) {
		var free []string
		for _, id := range ids {
			if day == search.DayTomorrow && numbers[id] == 11 {
				free = append(free, id)
			}
		}
		return free, nil
	})
	near := &search.RadiusFilter{Latitude: 52.1935, Longitude: 21.0230, RadiusMeters: 50_000}

	// Only Warsztat Mokotów (1) and Bawaria Garage (2) change oil in this part of the map.
	area := &search.Bounds{South: 52.18, West: 20.99, North: 52.20, East: 21.03}
	got := found(t, service, numbers, search.Query{Text: "замена масла", Area: area})
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2}) {
		t.Errorf("in the area = %v, want [1 2]", got)
	}
	if got := found(t, service, numbers, search.Query{Text: "замена масла", FreeOn: search.DayTomorrow}); !slices.Equal(got, []int{11}) {
		t.Errorf("free tomorrow = %v, want [11]", got)
	}
	// Pages of two check that the cursor follows the chosen order; a car make adds a parameter to the score.
	if got := found(t, service, numbers, search.Query{Text: "замена масла", Sort: search.SortSoon, CarMake: "BMW", Limit: 2}); len(got) != 6 || !slices.Equal(got[:3], []int{8, 11, 3}) {
		t.Errorf("soonest first = %v, want 8, 11, 3 and three more", got)
	}
	if got := found(t, service, numbers, search.Query{Text: "замена масла", Radius: near, Sort: search.SortDistance, CarMake: "BMW", Limit: 2}); !slices.Equal(got, []int{1, 2, 7, 3, 11, 8}) {
		t.Errorf("nearest first = %v, want [1 2 7 3 11 8]", got)
	}
}

func TestOwnWordsAndMakeInTheName(t *testing.T) {
	pool, service := newQualityService(t)
	numbers := loadMockServices(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes, search_document)
		SELECT auto_service_point_id, 'Прокачка тормозов', 60, to_tsvector('russian', 'Прокачка тормозов')
		FROM auto_service_point_sources WHERE source = 'dev-mock' AND external_id = '6'`); err != nil {
		t.Fatal(err)
	}
	if got := found(t, service, numbers, search.Query{Text: "прокачка тормозов"}); !slices.Equal(got, []int{6}) {
		t.Errorf("offer in the words of the owner = %v, want [6]", got)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE auto_service_points SET name = 'Toyota Corner', search_name = 'toyota corner',
			search_document = to_tsvector('russian', 'Toyota Corner')
		WHERE id = (SELECT auto_service_point_id FROM auto_service_point_sources WHERE source = 'dev-mock' AND external_id = '16')`); err != nil {
		t.Fatal(err)
	}
	if got := found(t, service, numbers, search.Query{Text: "toyota"}); !slices.Contains(got, 16) || got[len(got)-1] != 16 {
		t.Errorf("make = %v, want the car wash 16 last", got)
	}
}

func TestMakeDoesNotHideServicesForAnyCar(t *testing.T) {
	pool, service := newQualityService(t)
	numbers := loadMockServices(t, pool)
	washes := map[int]bool{}
	for id, number := range numbers {
		var isWash bool
		if err := pool.QueryRow(context.Background(), `SELECT category = 'car_wash' FROM auto_service_points WHERE id = $1::uuid`, id).Scan(&isWash); err != nil {
			t.Fatal(err)
		}
		if isWash {
			washes[number] = true
		}
	}
	countWashes := func(found []int) (count int) {
		for _, number := range found {
			if washes[number] {
				count++
			}
		}
		return count
	}
	wash := []string{"car_wash"}
	for name, query := range map[string]search.Query{
		"make in the text": {Text: "bmw", Categories: wash},
		"make as a filter": {Makes: []string{"bmw"}, Categories: wash},
		"work in the text": {Text: "мойка bmw"},
	} {
		if got := found(t, service, numbers, query); len(washes) == 0 || countWashes(got) != len(washes) {
			t.Errorf("%s: found %v, want all car washes %v", name, got, washes)
		}
	}
	garages := found(t, service, numbers, search.Query{Text: "bmw"})
	if len(garages) == 0 || countWashes(garages) != 0 {
		t.Errorf("a make alone = %v, want its garages without car washes", garages)
	}
	if got := found(t, service, numbers, search.Query{Text: "bmw", Categories: []string{"car_repair"}}); len(got) != len(garages) {
		t.Errorf("garages of the make = %v, want %v", got, garages)
	}

	// A wash that names its makes takes only them.
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO auto_service_point_tags (auto_service_point_id, tag_id)
		SELECT s.id, t.id FROM auto_service_points s, tags t WHERE s.category = 'car_wash' AND t.slug = 'porsche'`); err != nil {
		t.Fatal(err)
	}
	if got := found(t, service, numbers, search.Query{Text: "bmw", Categories: wash}); len(got) != 0 {
		t.Errorf("washes for Porsche only = %v, want none for BMW", got)
	}
}
