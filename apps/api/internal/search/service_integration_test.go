package search_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/search"
	"pasat/apps/api/internal/searchindex"
)

func TestSearchService(t *testing.T) {
	pool, service := newQualityService(t)
	numbers := loadMockServices(t, pool)
	ctx := context.Background()

	list := func(t *testing.T, query search.Query) search.Page {
		t.Helper()
		if query.Limit == 0 {
			query.Limit = 50
		}
		query.Weights = searchWeights()
		page, err := service.List(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
	found := func(page search.Page) []int {
		result := make([]int, 0, len(page.Items))
		for _, item := range page.Items {
			result = append(result, numbers[item.ID])
		}
		return result
	}

	t.Run("every name of the dictionary means itself", func(t *testing.T) {
		snapshot, err := dictionary.New(pool).Snapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, tag := range append(slices.Clone(snapshot.Works), snapshot.Makes...) {
			parts := list(t, search.Query{Text: tag.NameRU, Limit: 1}).Interpretation.Parts
			if len(parts) != 1 || !slices.Contains(parts[0].Slugs, tag.Slug) {
				t.Errorf("%q is understood as %+v", tag.NameRU, parts)
			}
		}
	})

	t.Run("pages follow one order", func(t *testing.T) {
		for _, text := range []string{"", "замена масла", "то", "шиномонтаж варшавский замок"} {
			whole := list(t, search.Query{Text: text})
			var paged []int
			query := search.Query{Text: text, Limit: 2}
			for pages := 0; ; pages++ {
				page := list(t, query)
				if page.Total != whole.Total || (page.Relaxed == nil) != (whole.Relaxed == nil) {
					t.Fatalf("%q: page %d has total %d and relaxed %v, want %d and %v", text, pages, page.Total, page.Relaxed, whole.Total, whole.Relaxed)
				}
				paged = append(paged, found(page)...)
				if page.NextCursor == nil {
					break
				}
				query.RawCursor = *page.NextCursor
			}
			if !slices.Equal(paged, found(whole)) {
				t.Errorf("%q: pages give %v, the whole list is %v", text, paged, found(whole))
			}
		}
	})

	t.Run("the clock of the first page is kept", func(t *testing.T) {
		first := list(t, search.Query{Text: "замена масла открыто сейчас", Limit: 1})
		if first.NextCursor == nil {
			t.Fatalf("total %d, want several services", first.Total)
		}
		day := time.Date(2026, time.December, 23, 11, 0, 0, 0, time.UTC)
		service.SetClock(func() time.Time { return day.Add(12 * time.Hour) })
		defer service.SetClock(func() time.Time { return day })
		second := list(t, search.Query{Text: "замена масла открыто сейчас", Limit: 1, RawCursor: *first.NextCursor})
		if second.Total != first.Total {
			t.Errorf("total changed from %d to %d between pages", first.Total, second.Total)
		}
	})

	t.Run("a cursor of another query is refused", func(t *testing.T) {
		cursor := list(t, search.Query{Text: "замена масла", Limit: 1}).NextCursor
		if _, err := service.List(ctx, search.Query{Text: "шиномонтаж", Limit: 1, RawCursor: *cursor, Weights: searchWeights()}); err == nil {
			t.Error("the cursor was accepted")
		}
	})

	t.Run("a garage car changes the order only", func(t *testing.T) {
		plain := list(t, search.Query{Text: "замена масла"})
		withCar := list(t, search.Query{Text: "замена масла", CarMake: "БМВ X5"})
		if withCar.CarMake == nil || withCar.CarMake.Slug != "bmw" {
			t.Fatalf("car make = %+v", withCar.CarMake)
		}
		before, after := found(plain), found(withCar)
		if !slices.ContainsFunc(withCar.Items[0].Tags, func(tag search.ServiceTag) bool { return tag.Slug == "bmw" }) {
			t.Errorf("the first service does not work with BMW: %v", after)
		}
		slices.Sort(before)
		slices.Sort(after)
		if !slices.Equal(before, after) {
			t.Errorf("services changed from %v to %v", before, after)
		}
	})

	t.Run("the filter that hides everything is named", func(t *testing.T) {
		page := list(t, search.Query{Text: "техосмотр", PriceCategory: "premium"})
		if page.Total != 0 || page.Limiting == nil || page.Limiting.Parameter != "price_category" || page.Limiting.Total != 3 {
			t.Errorf("total %d, limiting %+v", page.Total, page.Limiting)
		}
	})

	t.Run("a changed card is found by its new text", func(t *testing.T) {
		var id string
		if err := pool.QueryRow(ctx, `
			UPDATE auto_service_points SET name = 'Ёлка Łódź & Co' WHERE name = 'Szybki Olej' RETURNING id::text
		`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		indexPoint(t, pool, id)
		for _, text := range []string{"елка лодзь", "ЁЛКА ŁÓDŹ", "elka lodz"} {
			if page := list(t, search.Query{Text: text}); len(page.Items) == 0 || page.Items[0].ID != id {
				t.Errorf("%q does not find the renamed card", text)
			}
		}
		if page := list(t, search.Query{Text: "Szybki Olej"}); len(page.Items) > 0 && page.Items[0].Name == "Szybki Olej" {
			t.Error("the old name is still there")
		}
	})

	t.Run("phones", func(t *testing.T) {
		var id string
		if err := pool.QueryRow(ctx, `SELECT id::text FROM auto_service_points WHERE name = 'Guma 24'`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO service_point_phones (auto_service_point_id, phone, source)
			VALUES ($1::uuid, '+48601777001', 'card'), ($1::uuid, '+48601777002', 'member'), ($1::uuid, '+48601777003', 'admin')
		`, id); err != nil {
			t.Fatal(err)
		}
		for text, want := range map[string]int{
			"+48 601 777 001": 1, "601777001": 1, "0048 601-777-001": 1,
			"+48 22 000 00 13": 1,                   // the main phone
			"601 777 002":      0, "601 777 003": 0, // not public
		} {
			if page := list(t, search.Query{Text: text}); page.Total != want {
				t.Errorf("%q finds %d services, want %d", text, page.Total, want)
			}
		}
	})

	t.Run("suggestions", func(t *testing.T) {
		suggest := func(text string) search.Suggestions {
			result, err := service.Suggest(ctx, text)
			if err != nil {
				t.Fatalf("suggest %q: %v", text, err)
			}
			return result
		}
		if works := suggest("замена мас").Works; len(works) == 0 || works[0].Slug != "oil-change" {
			t.Errorf("works = %+v", works)
		}
		if makes := suggest("замена масла бм").Makes; len(makes) == 0 || makes[0].Query != "замена масла BMW" {
			t.Errorf("makes = %+v", makes)
		}
		if services := suggest("бавар").Services; len(services) == 0 || services[0].Name != "Bawaria Garage" {
			t.Errorf("services = %+v", services)
		}
		if addresses := suggest("мокот").Addresses; len(addresses) == 0 || addresses[0].Kind != "area" {
			t.Errorf("addresses = %+v", addresses)
		}
		for _, text := range []string{"", " ", "а", "%", "__", "' OR 1=1 --", "a & | ! ( )", `\`, "<script>", strings.Repeat("ш ", 100), "\u0301\u0301"} {
			suggest(text)
			list(t, search.Query{Text: strings.TrimSpace(text)})
		}
	})

	t.Run("events keep no personal data", func(t *testing.T) {
		// Events are written in the background, so earlier searches may still be on the way.
		list(t, search.Query{Text: "замена масла bmw"})
		list(t, search.Query{Text: "501 002 003"})
		var kept, dropped, leaked int
		for range 100 {
			if err := pool.QueryRow(ctx, `
				SELECT count(*) FILTER (WHERE properties->>'query' = 'замена масла bmw'),
					count(*) FILTER (WHERE properties ? 'query_dropped'),
					count(*) FILTER (WHERE properties::text LIKE '%501%')
				FROM analytics_events WHERE event_name = 'search'`).Scan(&kept, &dropped, &leaked); err != nil {
				t.Fatal(err)
			}
			if kept > 0 && dropped > 0 {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if kept != 1 || dropped == 0 || leaked != 0 {
			t.Errorf("kept %d, dropped %d, leaked %d", kept, dropped, leaked)
		}
	})
}

func indexPoint(t *testing.T, pool *pgxpool.Pool, pointID string) {
	t.Helper()
	ctx := context.Background()
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return searchindex.Points(ctx, tx, pointID) }); err != nil {
		t.Fatal(err)
	}
}
