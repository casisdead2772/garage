package serviceoffers_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/httpserver"
	"pasat/apps/api/internal/serviceoffers"
)

const offerIntegrationSecret = "service-offer-integration-secret-at-least-32-bytes"

type offerActor struct {
	id    string
	token string
}

func TestServiceOfferHTTPScenarios(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run PostgreSQL HTTP scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var pointID string
	if err := pool.QueryRow(ctx, `INSERT INTO auto_service_points (name, category, location) VALUES ('offer integration', 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography) RETURNING id::text`).Scan(&pointID); err != nil {
		t.Fatal(err)
	}
	tokens := auth.NewTokenManager(offerIntegrationSecret)
	owner := createOfferActor(t, pool, tokens, 1)
	outsider := createOfferActor(t, pool, tokens, 2)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = $1::uuid`, pointID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, []string{owner.id, outsider.id})
	})
	if _, err := pool.Exec(ctx, `INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role) VALUES ($1::uuid, $2::uuid, 'owner')`, pointID, owner.id); err != nil {
		t.Fatal(err)
	}
	var workID, makeID, inactiveWorkID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO tags (kind, slug, name_ru, work_level)
		VALUES ('specialization', 'brake-pad-replacement', 'Замена тормозных колодок', 'basic')
		ON CONFLICT (kind, slug) DO UPDATE
		SET name_ru = EXCLUDED.name_ru, work_level = EXCLUDED.work_level
		RETURNING id::text
	`).Scan(&workID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO tags (kind, slug, name_ru, work_level)
		VALUES ('vehicle_make', 'bmw', 'BMW', NULL)
		ON CONFLICT (kind, slug) DO UPDATE
		SET name_ru = EXCLUDED.name_ru, work_level = EXCLUDED.work_level
		RETURNING id::text
	`).Scan(&makeID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO tags (kind, slug, name_ru, work_level, is_active) VALUES ('specialization', $1, 'Inactive work', 'basic', false) RETURNING id::text`, "inactive-"+pointID).Scan(&inactiveWorkID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM tags WHERE id = $1::uuid`, inactiveWorkID)
	})

	cfg := &config.Config{
		DatabaseURL: databaseURL, AllowedOrigins: []string{"http://localhost"},
		Environment: "test", AuthTokenSecret: offerIntegrationSecret, SearchWeights: config.DefaultSearchWeights(),
	}
	e := httpserver.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool)
	server := httptest.NewServer(e)
	defer server.Close()
	client := server.Client()
	offersURL := server.URL + "/api/v1/service/points/" + pointID + "/services"

	status, body := offerRequest(client, http.MethodGet, offersURL, "", nil)
	assertOfferStatus(t, status, body, http.StatusUnauthorized)
	status, body = offerRequest(client, http.MethodGet, offersURL, outsider.token, nil)
	assertOfferStatus(t, status, body, http.StatusNotFound)
	status, body = offerRequest(client, http.MethodGet, offersURL, owner.token, nil)
	assertOfferStatus(t, status, body, http.StatusOK)

	valid := map[string]any{
		"work_id": workID,
		"name":    "Замена тормозных колодок", "description": "Передняя ось", "duration_minutes": 90,
		"price_kind": "range", "price_minor": 12050, "price_to_minor": 18000,
		"currency": "PLN", "price_includes": "labor", "price_conditions": "Состояние крепежа", "is_active": true,
	}
	invalid := []map[string]any{
		offerPayload(valid, "name", "bad price", "price_kind", "exact", "price_minor", nil),
		offerPayload(valid, "name", "bad range", "price_to_minor", 10000),
		offerPayload(valid, "name", "bad unknown", "price_kind", "unknown"),
		offerPayload(valid, "name", "missing work", "work_id", nil),
		offerPayload(valid, "name", "make is not work", "work_id", makeID),
		offerPayload(valid, "name", "inactive work", "work_id", inactiveWorkID),
	}
	for _, payload := range invalid {
		status, body = offerRequest(client, http.MethodPost, offersURL, owner.token, payload)
		assertOfferStatus(t, status, body, http.StatusBadRequest)
	}
	status, body = offerRequest(client, http.MethodPost, offersURL, outsider.token, valid)
	assertOfferStatus(t, status, body, http.StatusNotFound)
	status, body = offerRequest(client, http.MethodPost, offersURL, owner.token, valid)
	assertOfferStatus(t, status, body, http.StatusCreated)
	var created serviceoffers.Offer
	decodeOfferJSON(t, body, &created)
	if created.PriceKind != "range" || created.PriceMinor == nil || *created.PriceMinor != 12050 || created.PriceUpdatedAt == nil {
		t.Fatalf("unexpected created offer: %s", body)
	}
	var rawCreated map[string]any
	decodeOfferJSON(t, body, &rawCreated)
	if _, exposed := rawCreated["price_updated_by"]; exposed {
		t.Fatalf("price author leaked into JSON: %s", body)
	}
	for _, key := range []string{"price_source_sha256", "import_source", "import_external_id", "import_managed"} {
		if _, exposed := rawCreated[key]; exposed {
			t.Fatalf("internal field %s leaked into JSON: %s", key, body)
		}
	}
	if created.Work == nil || created.Work.ID != workID || created.Work.Level != "basic" || created.PriceSourceType != "owner" {
		t.Fatalf("created offer has incorrect work or provenance: %s", body)
	}
	status, body = offerRequest(client, http.MethodPost, offersURL, owner.token, valid)
	assertOfferStatus(t, status, body, http.StatusConflict)

	publicURL := server.URL + "/api/v1/auto-service-points/" + pointID
	assertPublicOffer(t, client, publicURL, created.ID, true)
	var pointLinks int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM auto_service_point_tags WHERE auto_service_point_id = $1::uuid AND tag_id = $2::uuid`, pointID, workID).Scan(&pointLinks); err != nil {
		t.Fatal(err)
	}
	if pointLinks != 0 {
		t.Fatal("creating an offer automatically created a point-tag link")
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO auto_service_point_tags (auto_service_point_id, tag_id, status, requested_by, evidence)
		VALUES ($1::uuid, $2::uuid, 'pending', $3::uuid, '{}')
	`, pointID, workID, owner.id); err != nil {
		t.Fatal(err)
	}
	assertWorkLevel(t, client, server.URL+"/api/v1/specialization-tags", "", "brake-pad-replacement", "basic")
	assertWorkLevel(t, client, server.URL+"/api/v1/service/specialization-tags", owner.token, "brake-pad-replacement", "basic")

	status, body = offerRequest(client, http.MethodGet, publicURL+"/slots", "", nil)
	assertOfferStatus(t, status, body, http.StatusOK)
	var slots struct {
		Services []struct {
			ID              string              `json:"id"`
			Work            *serviceoffers.Work `json:"work"`
			PriceKind       string              `json:"price_kind"`
			PriceToMinor    *int64              `json:"price_to_minor"`
			PriceIncludes   string              `json:"price_includes"`
			PriceConditions string              `json:"price_conditions"`
		} `json:"services"`
	}
	decodeOfferJSON(t, body, &slots)
	foundInBooking := false
	for _, item := range slots.Services {
		if item.ID == created.ID {
			foundInBooking = item.Work != nil && item.Work.ID == workID && item.PriceKind == "range" && item.PriceToMinor != nil && *item.PriceToMinor == 18000 && item.PriceIncludes == "labor"
		}
	}
	if !foundInBooking {
		t.Fatalf("offer price is not available to booking: %s", body)
	}

	offerURL := offersURL + "/" + created.ID
	expectedImportExternalID := "offer-" + created.ID
	if _, err := pool.Exec(ctx, `
		UPDATE services SET price_source_type = 'local_document', price_source_url = '',
			price_source_retrieved_at = now(), price_source_attribution = 'Локальная диагностическая карта',
			price_source_sha256 = decode('000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f', 'hex'),
			import_source = 'local_diagnostic_card', import_external_id = $2, import_managed = true
		WHERE id = $1::uuid
	`, created.ID, expectedImportExternalID); err != nil {
		t.Fatal(err)
	}
	nameOnly := offerPayload(valid, "name", "Замена передних колодок", "updated_at", created.UpdatedAt)
	status, body = offerRequest(client, http.MethodPut, offerURL, owner.token, nameOnly)
	assertOfferStatus(t, status, body, http.StatusOK)
	var renamed serviceoffers.Offer
	decodeOfferJSON(t, body, &renamed)
	if renamed.PriceUpdatedAt == nil || !renamed.PriceUpdatedAt.Equal(*created.PriceUpdatedAt) {
		t.Fatalf("name-only update refreshed price metadata: before=%v after=%v", created.PriceUpdatedAt, renamed.PriceUpdatedAt)
	}
	if renamed.PriceSourceType != "local_document" || renamed.PriceSourceAttribution != "Локальная диагностическая карта" || renamed.PriceSourceRetrievedAt == nil {
		t.Fatalf("name-only update changed price provenance: %s", body)
	}
	var importSource, importExternalID string
	var importManaged bool
	if err := pool.QueryRow(ctx, `SELECT import_source, import_external_id, import_managed FROM services WHERE id = $1::uuid`, created.ID).Scan(&importSource, &importExternalID, &importManaged); err != nil {
		t.Fatal(err)
	}
	if importSource != "local_diagnostic_card" || importExternalID != expectedImportExternalID || importManaged {
		t.Fatalf("manual PUT did not preserve keys and clear import_managed: %q %q %v", importSource, importExternalID, importManaged)
	}
	status, body = offerRequest(client, http.MethodPut, offerURL, owner.token, nameOnly)
	assertOfferStatus(t, status, body, http.StatusConflict)

	newPrice := offerPayload(nameOnly, "price_kind", "exact", "price_minor", 9999, "price_to_minor", nil, "updated_at", renamed.UpdatedAt)
	raceStatuses := runOfferRace(client, offerURL, owner.token, newPrice)
	if !((raceStatuses[0] == http.StatusOK && raceStatuses[1] == http.StatusConflict) ||
		(raceStatuses[1] == http.StatusOK && raceStatuses[0] == http.StatusConflict)) {
		t.Fatalf("offer update race returned %v, want one 200 and one 409", raceStatuses)
	}

	status, body = offerRequest(client, http.MethodGet, offersURL, owner.token, nil)
	assertOfferStatus(t, status, body, http.StatusOK)
	var list struct {
		Items []serviceoffers.Offer `json:"items"`
	}
	decodeOfferJSON(t, body, &list)
	var current *serviceoffers.Offer
	for index := range list.Items {
		if list.Items[index].ID == created.ID {
			current = &list.Items[index]
		}
	}
	if current == nil || current.PriceKind != "exact" || current.PriceMinor == nil || *current.PriceMinor != 9999 {
		t.Fatalf("winning offer update was not preserved: %s", body)
	}
	if current.PriceSourceType != "owner" || current.PriceSourceURL != "" || current.PriceSourceRetrievedAt != nil || current.PriceSourceAttribution != "" {
		t.Fatalf("manual price change retained old provenance: %s", body)
	}
	hidden := offerPayload(newPrice, "is_active", false, "updated_at", current.UpdatedAt)
	status, body = offerRequest(client, http.MethodPut, offerURL, owner.token, hidden)
	assertOfferStatus(t, status, body, http.StatusOK)
	assertPublicOffer(t, client, publicURL, created.ID, false)
}

func assertWorkLevel(t *testing.T, client *http.Client, url, token, slug, expected string) {
	t.Helper()
	status, body := offerRequest(client, http.MethodGet, url, token, nil)
	assertOfferStatus(t, status, body, http.StatusOK)
	var response struct {
		Items []struct {
			Slug  string  `json:"slug"`
			Level *string `json:"level"`
		} `json:"items"`
	}
	decodeOfferJSON(t, body, &response)
	for _, item := range response.Items {
		if item.Slug == slug {
			if item.Level == nil || *item.Level != expected {
				t.Fatalf("work level = %v, want %s: %s", item.Level, expected, body)
			}
			return
		}
	}
	t.Fatalf("work %s not found: %s", slug, body)
}

func assertPublicOffer(t *testing.T, client *http.Client, publicURL, offerID string, expected bool) {
	t.Helper()
	status, body := offerRequest(client, http.MethodGet, publicURL, "", nil)
	assertOfferStatus(t, status, body, http.StatusOK)
	var point struct {
		Services []serviceoffers.Offer `json:"services"`
	}
	decodeOfferJSON(t, body, &point)
	found := false
	for _, offer := range point.Services {
		if offer.ID == offerID {
			found = true
		}
	}
	if found != expected {
		t.Fatalf("public offer visibility = %v, want %v: %s", found, expected, body)
	}
}

func offerPayload(base map[string]any, replacements ...any) map[string]any {
	result := make(map[string]any, len(base)+len(replacements)/2)
	for key, value := range base {
		result[key] = value
	}
	for index := 0; index < len(replacements); index += 2 {
		result[replacements[index].(string)] = replacements[index+1]
	}
	return result
}

func createOfferActor(t *testing.T, pool *pgxpool.Pool, tokens *auth.TokenManager, sequence int) offerActor {
	t.Helper()
	ctx := context.Background()
	phone := fmt.Sprintf("+48501%06d", (time.Now().UnixNano()/1000+int64(sequence))%10000000)
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (phone) VALUES ($1) RETURNING id::text`, phone).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1::uuid, 'service_staff')`, userID); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256([]byte(userID + "offer-integration"))
	var sessionID string
	if err := pool.QueryRow(ctx, `INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at) VALUES ($1::uuid, $2, now() + interval '1 hour') RETURNING id::text`, userID, hash[:]).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(userID, sessionID, []string{"service_staff"})
	if err != nil {
		t.Fatal(err)
	}
	return offerActor{id: userID, token: token}
}

func offerRequest(client *http.Client, method, url, token string, payload any) (int, []byte) {
	var reader io.Reader
	if payload != nil {
		encoded, _ := json.Marshal(payload)
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return 0, []byte(err.Error())
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return response.StatusCode, body
}

func decodeOfferJSON(t *testing.T, body []byte, target any) {
	t.Helper()
	if err := json.Unmarshal(body, target); err != nil {
		t.Fatalf("decode response %s: %v", body, err)
	}
}

func assertOfferStatus(t *testing.T, actual int, body []byte, expected int) {
	t.Helper()
	if actual != expected {
		t.Fatalf("HTTP status = %d, want %d; body: %s", actual, expected, body)
	}
}

func runOfferRace(client *http.Client, url, token string, payload map[string]any) [2]int {
	start := make(chan struct{})
	results := make(chan int, 2)
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			status, _ := offerRequest(client, http.MethodPut, url, token, payload)
			results <- status
		}()
	}
	close(start)
	wait.Wait()
	close(results)
	return [2]int{<-results, <-results}
}
