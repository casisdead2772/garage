package search_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/search"
	searchpostgres "pasat/apps/api/internal/search/postgres"
)

type rankingListResponse struct {
	Items []struct {
		ID string `json:"id"`
	} `json:"items"`
	Total      int     `json:"total"`
	NextCursor *string `json:"next_cursor"`
}

func TestRankedCatalogSearch(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run ranked catalog PostgreSQL scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to integration database: %v", err)
	}

	marker := fmt.Sprintf("rankingprobe%d", time.Now().UnixNano())
	pointIDs := make([]string, 0, 4)
	tagIDs := make([]string, 0, 2)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if len(pointIDs) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = ANY($1::uuid[])`, pointIDs); err != nil {
				t.Errorf("clean up ranking points: %v", err)
			}
		}
		if len(tagIDs) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM tags WHERE id = ANY($1::uuid[])`, tagIDs); err != nil {
				t.Errorf("clean up ranking tags: %v", err)
			}
		}
	})

	createTag := func(kind, slug, name string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO tags (kind, slug, name_ru, work_level)
			VALUES ($1, $2, $3, CASE WHEN $1 = 'specialization' THEN 'specialized' ELSE NULL END)
			RETURNING id::text
		`, kind, slug, name).Scan(&id); err != nil {
			t.Fatalf("create ranking tag: %v", err)
		}
		tagIDs = append(tagIDs, id)
		return id
	}
	brandTagID := createTag("vehicle_make", marker+"-bmw", marker+"make")
	workTagID := createTag("specialization", marker+"-steering-rack", marker+"work")

	createPoint := func(suffix, brand, description string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO auto_service_points (name, category, location, brand, description, address)
			VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(0, 0), 4326)::geography, $2, $3, 'Ranking test')
			RETURNING id::text
		`, marker+"-"+suffix, brand, description).Scan(&id); err != nil {
			t.Fatalf("create ranking point: %v", err)
		}
		pointIDs = append(pointIDs, id)
		indexPoint(t, pool, id)
		return id
	}
	addTag := func(pointID, tagID, status string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `
			INSERT INTO auto_service_point_tags (
				auto_service_point_id, tag_id, status, requested_by, evidence, verified_at
			) VALUES (
				$1::uuid, $2::uuid, $3, NULL, '{"curation":"manual_source_review"}'::jsonb,
				CASE WHEN $3 = 'verified' THEN now() ELSE NULL END
			)
		`, pointID, tagID, status); err != nil {
			t.Fatalf("link ranking tag: %v", err)
		}
	}

	exactID := createPoint("exact", "BMW", "")
	addTag(exactID, brandTagID, "verified")
	addTag(exactID, workTagID, "verified")
	// An offer with a price is the strongest evidence that the work is done here.
	if _, err := pool.Exec(ctx, `
		INSERT INTO services (auto_service_point_id, work_tag_id, name, duration_minutes, price_kind, price_minor, currency)
		VALUES ($1::uuid, $2::uuid, 'Ranking offer', 60, 'exact', 10000, 'PLN')
	`, exactID, workTagID); err != nil {
		t.Fatalf("create ranking offer: %v", err)
	}
	genericID := createPoint("generic", "", "")
	addTag(genericID, workTagID, "pending")
	// Only mentions the work in its description.
	textID := createPoint("text", "", marker+"work")
	createPoint("other", "", marker+"make")

	e := echo.New()
	configuredWeights := config.DefaultSearchWeights()
	search.NewHandler(search.NewService(searchpostgres.NewStore(pool), dictionary.New(pool)), search.Weights{
		Name:        configuredWeights.Name,
		VehicleMake: configuredWeights.VehicleMake,
		Work:        configuredWeights.Work,
		Text:        configuredWeights.Text,
		Quality:     search.QualityWeights(config.DefaultSearchQuality()),
	}).Register(e)
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)

	request := func(params url.Values) (int, []byte) {
		t.Helper()
		response, err := server.Client().Get(server.URL + "/api/v1/auto-service-points?" + params.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		return response.StatusCode, body
	}
	decodeList := func(body []byte) rankingListResponse {
		t.Helper()
		var result rankingListResponse
		if err := json.Unmarshal(body, &result); err != nil {
			t.Fatalf("decode list response %s: %v", body, err)
		}
		return result
	}

	query := marker + "work"
	params := url.Values{
		"q": {query}, "limit": {"1"},
		"lat": {"0"}, "lng": {"0"}, "radius": {"1000"},
	}
	status, body := request(params)
	if status != http.StatusOK {
		t.Fatalf("first page status = %d, body: %s", status, body)
	}
	firstPage := decodeList(body)
	if firstPage.Total != 3 || len(firstPage.Items) != 1 || firstPage.Items[0].ID != exactID || firstPage.NextCursor == nil {
		t.Fatalf("unexpected first ranked page: %s", body)
	}

	orderedIDs := []string{exactID}
	seen := map[string]struct{}{exactID: {}}
	cursor := firstPage.NextCursor
	for cursor != nil {
		params.Set("cursor", *cursor)
		status, body = request(params)
		if status != http.StatusOK {
			t.Fatalf("next page status = %d, body: %s", status, body)
		}
		page := decodeList(body)
		if len(page.Items) != 1 {
			t.Fatalf("next page must contain one item: %s", body)
		}
		id := page.Items[0].ID
		if _, duplicate := seen[id]; duplicate {
			t.Fatalf("cursor pagination duplicated point %s", id)
		}
		seen[id] = struct{}{}
		orderedIDs = append(orderedIDs, id)
		cursor = page.NextCursor
	}
	if len(orderedIDs) != 3 {
		t.Fatalf("cursor pagination returned %d points, want 3", len(orderedIDs))
	}
	genericIndex, textIndex := -1, -1
	for index, id := range orderedIDs {
		if id == genericID {
			genericIndex = index
		}
		if id == textID {
			textIndex = index
		}
	}
	if genericIndex < 0 || textIndex < 0 || genericIndex > textIndex {
		t.Fatalf("linked specialization must rank above description-only match: %v", orderedIDs)
	}

	// The make and the work are required together: points with only one of them are left out.
	status, body = request(url.Values{"q": {marker + "make " + marker + "work"}, "limit": {"10"}})
	if status != http.StatusOK {
		t.Fatalf("make and work status = %d, body: %s", status, body)
	}
	if both := decodeList(body); both.Total != 1 || both.Items[0].ID != exactID {
		t.Fatalf("make and work must be required together: %s", body)
	}

	params = url.Values{
		"q": {query}, "tag": {marker + "-steering-rack"}, "limit": {"10"},
		"lat": {"0"}, "lng": {"0"}, "radius": {"1000"},
	}
	status, body = request(params)
	if status != http.StatusOK {
		t.Fatalf("tag-filtered search status = %d, body: %s", status, body)
	}
	filtered := decodeList(body)
	if filtered.Total != 2 || len(filtered.Items) != 2 ||
		filtered.Items[0].ID != exactID || filtered.Items[1].ID != genericID || filtered.NextCursor != nil {
		t.Fatalf("unexpected tag-filtered ranking: %s", body)
	}

	legacyStatus, legacyBody := request(url.Values{"tag": {marker + "-bmw"}, "limit": {"10"}})
	if legacyStatus != http.StatusOK {
		t.Fatalf("legacy make tag status = %d, body: %s", legacyStatus, legacyBody)
	}
	legacyFiltered := decodeList(legacyBody)
	if legacyFiltered.Total != 1 || len(legacyFiltered.Items) != 1 || legacyFiltered.Items[0].ID != exactID {
		t.Fatalf("legacy vehicle make tag must remain supported: %s", legacyBody)
	}

	params = url.Values{
		"q": {query}, "tag": {marker + "-steering-rack"}, "make": {marker + "-bmw"}, "limit": {"10"},
		"lat": {"0"}, "lng": {"0"}, "radius": {"1000"},
	}
	status, body = request(params)
	if status != http.StatusOK {
		t.Fatalf("make+work filtered search status = %d, body: %s", status, body)
	}
	filtered = decodeList(body)
	if filtered.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].ID != exactID {
		t.Fatalf("make and work filters must compose by AND: %s", body)
	}

	params.Set("cursor", *firstPage.NextCursor)
	params.Set("category", "car_wash")
	status, body = request(params)
	if status != http.StatusBadRequest {
		t.Fatalf("cursor with changed filters status = %d, want 400; body: %s", status, body)
	}

	for name, geo := range map[string][3]string{
		"latitude":  {"0.01", "0", "1000"},
		"longitude": {"0", "0.01", "1000"},
		"radius":    {"0", "0", "2000"},
	} {
		params = url.Values{
			"q": {query}, "limit": {"1"}, "cursor": {*firstPage.NextCursor},
			"lat": {geo[0]}, "lng": {geo[1]}, "radius": {geo[2]},
		}
		status, body = request(params)
		if status != http.StatusBadRequest {
			t.Fatalf("cursor with changed %s status = %d, want 400; body: %s", name, status, body)
		}
	}

	status, body = request(url.Values{"cursor": {"not-a-cursor"}})
	if status != http.StatusBadRequest {
		t.Fatalf("invalid cursor status = %d, want 400; body: %s", status, body)
	}
}
