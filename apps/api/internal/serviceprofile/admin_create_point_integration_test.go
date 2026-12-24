package serviceprofile_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/httpserver"
)

func TestAdminCreatePointHTTPScenarios(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run admin point creation scenarios")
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

	tokens := auth.NewTokenManager(integrationSecret)
	admin := createActor(t, pool, tokens, "admin", 700)
	staff := createActor(t, pool, tokens, "service_staff", 701)
	var pointID string
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if pointID != "" {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = $1::uuid`, pointID); err != nil {
				t.Errorf("clean up created point: %v", err)
			}
		}
		for _, id := range []string{admin.id, staff.id} {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1::uuid`, id); err != nil {
				t.Errorf("clean up actor: %v", err)
			}
		}
	})

	cfg := &config.Config{
		DatabaseURL: databaseURL, AllowedOrigins: []string{"http://localhost"},
		Environment: "test", AuthTokenSecret: integrationSecret, UploadDir: t.TempDir(),
	}
	server := httptest.NewServer(httpserver.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool))
	t.Cleanup(server.Close)
	client := server.Client()
	endpoint := server.URL + "/api/v1/admin/service-points"
	payload := []byte(`{
		"name":"  Created service  ","name_ru":"  Созданный сервис  ","category":" car_repair ",
		"brand":"  Test brand  ","phone":"+48 505 550 102","website":"HTTP://Example.COM:80/docs",
		"description":"  Created description  ","price_category":" economy ",
		"opening_hours":"  Mo-Fr 09:00-18:00  ","address":"  Test address  ",
		"latitude":53.901,"longitude":27.561,"time_zone":"Europe/Warsaw"
	}`)

	status, body := apiRequest(client, http.MethodPost, endpoint, staff.token, payload)
	assertStatus(t, status, body, http.StatusForbidden)
	status, body = apiRequest(client, http.MethodPost, endpoint, "", payload)
	assertStatus(t, status, body, http.StatusUnauthorized)
	status, body = apiRequest(client, http.MethodPost, endpoint, admin.token, payload)
	assertStatus(t, status, body, http.StatusCreated)

	var created struct {
		ID                 string  `json:"id"`
		Name               string  `json:"name"`
		NameRU             *string `json:"name_ru"`
		Category           string  `json:"category"`
		Brand              *string `json:"brand"`
		Phone              *string `json:"phone"`
		Website            *string `json:"website"`
		OpeningHours       *string `json:"opening_hours"`
		Description        *string `json:"description"`
		PriceCategory      *string `json:"price_category"`
		Address            *string `json:"address"`
		City               string  `json:"city"`
		TimeZone           string  `json:"time_zone"`
		ClaimStatus        string  `json:"claim_status"`
		VerificationStatus string  `json:"verification_status"`
		IsActive           bool    `json:"is_active"`
	}
	decodeJSON(t, body, &created)
	pointID = created.ID
	if created.Name != "Created service" || created.Category != "car_repair" || !created.IsActive {
		t.Fatalf("unexpected created point: %s", body)
	}
	assertNullableString(t, "created name_ru", created.NameRU, "Созданный сервис")
	assertNullableString(t, "created brand", created.Brand, "Test brand")
	assertNullableString(t, "created phone", created.Phone, "+48505550102")
	assertNullableString(t, "created website", created.Website, "http://example.com/docs")
	assertNullableString(t, "created opening hours", created.OpeningHours, "Mo-Fr 09:00-18:00")
	assertNullableString(t, "created description", created.Description, "Created description")
	assertNullableString(t, "created price", created.PriceCategory, "economy")
	assertNullableString(t, "created address", created.Address, "Test address")
	if created.City != "Город" || created.TimeZone != "Europe/Warsaw" || created.ClaimStatus != "unclaimed" || created.VerificationStatus != "unverified" {
		t.Fatalf("creation defaults were not applied: %s", body)
	}

	var source, externalID, origin string
	if err := pool.QueryRow(ctx, `
		SELECT src.source, src.external_id, point.opening_hours_origin
		FROM auto_service_point_sources src
		JOIN auto_service_points point ON point.id = src.auto_service_point_id
		WHERE src.auto_service_point_id = $1::uuid
	`, pointID).Scan(&source, &externalID, &origin); err != nil {
		t.Fatal(err)
	}
	if source != "admin_manual" || externalID != pointID || origin != "manual" {
		t.Fatalf("unexpected source/provenance: %s %s %s", source, externalID, origin)
	}
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+pointID, "", nil)
	assertStatus(t, status, body, http.StatusOK)

	invalidPayloads := [][]byte{
		[]byte(`{"category":"car_repair","address":"Address","latitude":53.9,"longitude":27.56,"time_zone":"Europe/Warsaw"}`),
		[]byte(`{"name":"Test","category":"car_repair","address":"Address","latitude":91,"longitude":27.56,"time_zone":"Europe/Warsaw"}`),
		[]byte(`{"name":"Test","category":"car_repair","address":"Address","latitude":53.9,"longitude":27.56,"time_zone":"Invalid/Zone"}`),
		[]byte(`{"name":"No time zone","category":"car_repair","address":"Address","latitude":53.9,"longitude":27.56}`),
		[]byte(`{"name":"Local timezone","category":"car_repair","address":"Address","latitude":53.9,"longitude":27.56,"time_zone":"Local"}`),
		[]byte(`{"name":"Both hours","category":"car_repair","address":"Address","latitude":53.9,"longitude":27.56,"time_zone":"Europe/Warsaw","opening_hours":"Mo-Fr 09:00-18:00","opening_hours_rules":[]}`),
		[]byte(`{"name":"Null hours","category":"car_repair","address":"Address","latitude":53.9,"longitude":27.56,"time_zone":"Europe/Warsaw","opening_hours":null}`),
		[]byte(`{"name":"Null rules","category":"car_repair","address":"Address","latitude":53.9,"longitude":27.56,"time_zone":"Europe/Warsaw","opening_hours_rules":null}`),
		[]byte(`{"name":"Unknown field","category":"car_repair","address":"Address","latitude":53.9,"longitude":27.56,"time_zone":"Europe/Warsaw","claim_status":"claimed"}`),
	}
	for _, invalid := range invalidPayloads {
		status, body = apiRequest(client, http.MethodPost, endpoint, admin.token, invalid)
		assertStatus(t, status, body, http.StatusBadRequest)
	}
	var rejectedCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM auto_service_points
		WHERE name IN ('Local timezone', 'Null hours', 'Null rules')
	`).Scan(&rejectedCount); err != nil {
		t.Fatal(err)
	}
	if rejectedCount != 0 {
		t.Fatalf("invalid create requests persisted %d points", rejectedCount)
	}
}
