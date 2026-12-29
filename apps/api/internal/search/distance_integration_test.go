package search_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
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

func TestCatalogDistanceMeters(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run catalog distance PostgreSQL scenarios")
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

	marker := fmt.Sprintf("distanceprobe%d", time.Now().UnixNano())
	pointIDs := make([]string, 0, 3)
	var tagID string
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if len(pointIDs) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = ANY($1::uuid[])`, pointIDs); err != nil {
				t.Errorf("clean up distance points: %v", err)
			}
		}
		if tagID != "" {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM tags WHERE id = $1::uuid`, tagID); err != nil {
				t.Errorf("clean up distance tag: %v", err)
			}
		}
	})

	if err := pool.QueryRow(ctx, `
		INSERT INTO tags (kind, slug, name_ru, work_level)
		VALUES ('specialization', $1, 'Distance integration', 'specialized')
		RETURNING id::text
	`, marker).Scan(&tagID); err != nil {
		t.Fatalf("create distance tag: %v", err)
	}
	createPoint := func(suffix string, longitude, latitude float64) string {
		t.Helper()
		var pointID string
		if err := pool.QueryRow(ctx, `
			INSERT INTO auto_service_points (name, category, location)
			VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint($2, $3), 4326)::geography)
			RETURNING id::text
		`, marker+"-"+suffix, longitude, latitude).Scan(&pointID); err != nil {
			t.Fatalf("create distance point: %v", err)
		}
		pointIDs = append(pointIDs, pointID)
		if _, err := pool.Exec(ctx, `
			INSERT INTO auto_service_point_tags (auto_service_point_id, tag_id)
			VALUES ($1::uuid, $2::uuid)
		`, pointID, tagID); err != nil {
			t.Fatalf("link distance tag: %v", err)
		}
		indexPoint(t, pool, pointID)
		return pointID
	}

	const latitude = 53.9
	const longitude = 27.55
	nearID := createPoint("near", longitude, latitude)
	middleID := createPoint("middle", longitude+0.005, latitude)
	farID := createPoint("far", longitude+0.01, latitude)
	expectedIDs := []string{nearID, middleID, farID}
	expectedDistances := make(map[string]float64, len(expectedIDs))
	for _, pointID := range expectedIDs {
		var distance float64
		if err := pool.QueryRow(ctx, `
			SELECT ST_Distance(location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography)
			FROM auto_service_points WHERE id = $3::uuid
		`, longitude, latitude, pointID).Scan(&distance); err != nil {
			t.Fatalf("calculate expected distance: %v", err)
		}
		expectedDistances[pointID] = distance
	}

	e := echo.New()
	weights := config.DefaultSearchWeights()
	search.NewHandler(search.NewService(searchpostgres.NewStore(pool), dictionary.New(pool)), search.Weights{
		Name: weights.Name, VehicleMake: weights.VehicleMake, Work: weights.Work, Text: weights.Text,
	}).Register(e)
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	request := func(params url.Values) []byte {
		t.Helper()
		response, err := server.Client().Get(server.URL + "/api/v1/auto-service-points?" + params.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("catalog status = %d, want 200", response.StatusCode)
		}
		var body json.RawMessage
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return body
	}

	withoutGeo := request(url.Values{"tag": {marker}, "limit": {"10"}})
	var rawList struct {
		Items []map[string]json.RawMessage `json:"items"`
		Total int                          `json:"total"`
	}
	if err := json.Unmarshal(withoutGeo, &rawList); err != nil {
		t.Fatalf("decode catalog without geo: %v", err)
	}
	if rawList.Total != 3 || len(rawList.Items) != 3 {
		t.Fatalf("catalog without geo returned %d/%d items, want 3/3: %s", rawList.Total, len(rawList.Items), withoutGeo)
	}
	for _, item := range rawList.Items {
		distance, ok := item["distance_meters"]
		if !ok || string(distance) != "null" {
			t.Fatalf("distance_meters without geo = %s (present %v), want explicit null: %s", distance, ok, withoutGeo)
		}
	}

	withGeo := request(url.Values{
		"tag": {marker}, "limit": {"10"},
		"lat": {fmt.Sprint(latitude)}, "lng": {fmt.Sprint(longitude)}, "radius": {"2000"},
	})
	var list struct {
		Items []struct {
			ID             string   `json:"id"`
			DistanceMeters *float64 `json:"distance_meters"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(withGeo, &list); err != nil {
		t.Fatalf("decode catalog with geo: %v", err)
	}
	if list.Total != 3 || len(list.Items) != 3 {
		t.Fatalf("catalog with geo returned %d/%d items, want 3/3: %s", list.Total, len(list.Items), withGeo)
	}
	for index, item := range list.Items {
		if item.ID != expectedIDs[index] {
			t.Fatalf("item %d = %s, want %s; equal-rank distance order is wrong: %s", index, item.ID, expectedIDs[index], withGeo)
		}
		if item.DistanceMeters == nil || math.Abs(*item.DistanceMeters-expectedDistances[item.ID]) > 0.000001 {
			t.Fatalf("distance for %s = %v, want %f: %s", item.ID, item.DistanceMeters, expectedDistances[item.ID], withGeo)
		}
	}
}
