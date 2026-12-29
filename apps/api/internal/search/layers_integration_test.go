package search_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/search"
)

const customerLatitude, customerLongitude = 52.23, 21.01

// layerPoint creates a service with an empty card ten kilometres from the customer.
func layerPoint(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO auto_service_points (name, category, location, time_zone)
		VALUES ($1, 'car_wash', ST_SetSRID(ST_MakePoint(21.01, 52.32), 4326)::geography, 'Europe/Warsaw')
		RETURNING id::text`, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func change(t *testing.T, pool *pgxpool.Pool, statement, id string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), statement, id); err != nil {
		t.Fatal(err)
	}
}

const (
	workTag = `INSERT INTO auto_service_point_tags (auto_service_point_id, tag_id, status, evidence)
		SELECT $1::uuid, id, 'pending', '{}' FROM tags WHERE slug = 'oil-change'`
	workOffer = `INSERT INTO services (auto_service_point_id, work_tag_id, name, duration_minutes)
		SELECT $1::uuid, id, 'Замена масла', 60 FROM tags WHERE slug = 'oil-change'`

	moveClose = `UPDATE auto_service_points SET location = ST_SetSRID(ST_MakePoint(21.01, 52.23), 4326)::geography WHERE id = $1::uuid`
	openHours = `INSERT INTO auto_service_point_opening_hours (point_id, weekday, opens_at, closes_at)
		SELECT $1::uuid, day, '00:00', '00:00' FROM generate_series(0, 6) day`
	verify   = `UPDATE auto_service_points SET verification_status = 'verified' WHERE id = $1::uuid`
	fillCard = `UPDATE auto_service_points SET phone = '+48600999002', website = 'https://example.test', address = 'Testowa 1',
		description = 'Test', image_url = 'https://example.test/a.jpg' WHERE id = $1::uuid`
)

func layerOrder(t *testing.T, pool *pgxpool.Pool, service *search.Service, ids ...string) []string {
	t.Helper()
	for _, id := range ids {
		indexPoint(t, pool, id)
	}
	page, err := service.List(context.Background(), search.Query{
		Text: "замена масла", Limit: 50, Weights: searchWeights(),
		Radius: &search.RadiusFilter{Latitude: customerLatitude, Longitude: customerLongitude, RadiusMeters: 50000},
	})
	if err != nil {
		t.Fatal(err)
	}
	found := make([]string, 0, len(page.Items))
	for _, item := range page.Items {
		found = append(found, item.ID)
	}
	return found
}

func TestQualityNeverBeatsRelevance(t *testing.T) {
	pool, service := newQualityService(t)
	// The first service offers the work and has nothing else. The second is only tagged with it
	// and has every quality signal at its best.
	relevant, good := layerPoint(t, pool, "Relevant"), layerPoint(t, pool, "Good")
	change(t, pool, workOffer, relevant)
	for _, statement := range []string{workTag, moveClose, openHours, verify, fillCard} {
		change(t, pool, statement, good)
	}
	addFreeTime(t, pool, service, map[string]int{good: 1}, map[int]int{1: 0})
	if found := layerOrder(t, pool, service, relevant, good); !slices.Equal(found, []string{relevant, good}) {
		t.Fatalf("order = %v, want the more relevant %s first", found, relevant)
	}
}

func TestEachQualitySignalOrdersEqualServices(t *testing.T) {
	for name, improve := range map[string]func(*testing.T, *pgxpool.Pool, *search.Service, string){
		"distance":      func(t *testing.T, pool *pgxpool.Pool, _ *search.Service, id string) { change(t, pool, moveClose, id) },
		"verified":      func(t *testing.T, pool *pgxpool.Pool, _ *search.Service, id string) { change(t, pool, verify, id) },
		"complete card": func(t *testing.T, pool *pgxpool.Pool, _ *search.Service, id string) { change(t, pool, fillCard, id) },
		"open now":      func(t *testing.T, pool *pgxpool.Pool, _ *search.Service, id string) { change(t, pool, openHours, id) },
		"free time": func(t *testing.T, pool *pgxpool.Pool, service *search.Service, id string) {
			addFreeTime(t, pool, service, map[string]int{id: 1}, map[int]int{1: 0})
		},
	} {
		t.Run(name, func(t *testing.T) {
			pool, service := newQualityService(t)
			ids := []string{layerPoint(t, pool, "One"), layerPoint(t, pool, "Two")}
			for _, id := range ids {
				change(t, pool, workTag, id)
			}
			before := layerOrder(t, pool, service, ids...)
			if len(before) != 2 {
				t.Fatalf("found %v, want both services", before)
			}
			// Improve the one that loses the tie, so that only the signal can bring it up.
			improve(t, pool, service, before[1])
			if after := layerOrder(t, pool, service, ids...); !slices.Equal(after, []string{before[1], before[0]}) {
				t.Fatalf("order = %v, want %s first", after, before[1])
			}
		})
	}
}

func TestRotationChangesOrderOnlyBetweenDays(t *testing.T) {
	pool, service := newQualityService(t)
	const similar, days = 6, 12
	verified := layerPoint(t, pool, "Verified")
	change(t, pool, verify, verified)
	ids := []string{verified}
	for range similar {
		ids = append(ids, layerPoint(t, pool, "Similar"))
	}
	for _, id := range ids {
		change(t, pool, workTag, id)
		indexPoint(t, pool, id)
	}

	leaders := map[string]bool{}
	for day := range days {
		// The last second of a day: the following pages are requested on the next one.
		now := time.Date(2026, time.December, 1+day, 23, 59, 59, 0, time.UTC)
		service.SetClock(func() time.Time { return now })
		whole := layerOrder(t, pool, service)
		if len(whole) != len(ids) || whole[0] != verified {
			t.Fatalf("order = %v, want all %d services and the verified %s first", whole, len(ids), verified)
		}
		leaders[whole[1]] = true

		var paged []string
		for cursor := ""; ; {
			page, err := service.List(context.Background(), search.Query{
				Text: "замена масла", Limit: 2, RawCursor: cursor, Weights: searchWeights(),
				Radius: &search.RadiusFilter{Latitude: customerLatitude, Longitude: customerLongitude, RadiusMeters: 50000},
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range page.Items {
				paged = append(paged, item.ID)
			}
			if page.NextCursor == nil {
				break
			}
			cursor = *page.NextCursor
			now = now.Add(time.Second)
		}
		if !slices.Equal(paged, whole) {
			t.Fatalf("pages = %v, want the order of the first day %v", paged, whole)
		}
	}
	if len(leaders) < 2 {
		t.Fatalf("the same service leads on each of %d days", days)
	}
}
