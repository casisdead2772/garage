package serviceprofile_test

import (
	"context"
	"encoding/json"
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
	"pasat/apps/api/internal/openinghours"
)

func TestStructuredOpeningHoursHTTPScenarios(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run structured opening hours HTTP scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	pointID := createPoint(t, pool, "structured-hours-integration")
	tokens := auth.NewTokenManager(integrationSecret)
	owner := createActor(t, pool, tokens, "service_staff", 101)
	staff := createActor(t, pool, tokens, "service_staff", 102)
	admin := createActor(t, pool, tokens, "admin", 103)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM auto_service_points WHERE id = $1::uuid`, pointID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, []string{owner.id, staff.id, admin.id})
	})
	addMembership(t, pool, pointID, owner.id, "owner")
	addMembership(t, pool, pointID, staff.id, "staff")
	if _, err := pool.Exec(ctx, `
		UPDATE auto_service_points SET opening_hours = 'Mo-Fr raw import', opening_hours_origin = 'import' WHERE id = $1::uuid
	`, pointID); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{DatabaseURL: databaseURL, AllowedOrigins: []string{"http://localhost"}, Environment: "test", AuthTokenSecret: integrationSecret}
	server := httptest.NewServer(httpserver.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool))
	defer server.Close()
	client := server.Client()
	ownerURL := server.URL + "/api/v1/service/points/" + pointID
	adminURL := server.URL + "/api/v1/admin/service-points/" + pointID

	getPoint := func() cabinetPoint {
		t.Helper()
		status, body := apiRequest(client, http.MethodGet, ownerURL, owner.token, nil)
		assertStatus(t, status, body, http.StatusOK)
		var point cabinetPoint
		decodeJSON(t, body, &point)
		return point
	}
	current := getPoint()
	assertNullableString(t, "legacy raw fallback", current.OpeningHours, "Mo-Fr raw import")
	if len(current.OpeningHoursRules) != 0 {
		t.Fatalf("raw fallback unexpectedly has structured rules: %#v", current.OpeningHoursRules)
	}

	status, body := apiRequest(client, http.MethodPatch, adminURL, admin.token, pointPatch(current.UpdatedAt, `"description":"hours origin must survive"`))
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	var origin string
	if err := pool.QueryRow(ctx, `SELECT opening_hours_origin FROM auto_service_points WHERE id = $1::uuid`, pointID).Scan(&origin); err != nil {
		t.Fatal(err)
	}
	if origin != "import" {
		t.Fatalf("non-hours patch changed origin to %q", origin)
	}

	validWeek := integrationOpeningWeek()
	validBody := openingRulesPatch(t, current.UpdatedAt, validWeek)
	status, body = apiRequest(client, http.MethodPatch, ownerURL, staff.token, validBody)
	assertStatus(t, status, body, http.StatusForbidden)
	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, validBody)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	validBody = openingRulesPatch(t, current.UpdatedAt, validWeek)
	status, body = apiRequest(client, http.MethodPatch, adminURL, owner.token, validBody)
	assertStatus(t, status, body, http.StatusForbidden)

	overlap := integrationOpeningWeek()
	overlap = append(overlap, testOpenRule(0, "16:00", "18:00"))
	invalidRules := [][]openinghours.Rule{
		{},
		{testOpenRule(0, "09:00", "17:00")},
		overlap,
		{testOpenRule(0, "09:00:30", "17:00")},
	}
	for _, rules := range invalidRules {
		status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, openingRulesPatch(t, current.UpdatedAt, rules))
		assertStatus(t, status, body, http.StatusBadRequest)
	}
	bothFields := map[string]any{
		"updated_at": current.UpdatedAt.Format(time.RFC3339Nano), "opening_hours": "legacy",
		"opening_hours_rules": validWeek,
	}
	bothBody, err := json.Marshal(bothFields)
	if err != nil {
		t.Fatal(err)
	}
	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, bothBody)
	assertStatus(t, status, body, http.StatusBadRequest)
	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, []byte(`{"updated_at":"2026-12-13T12:34:56Z","opening_hours_origin":"import"}`))
	assertStatus(t, status, body, http.StatusBadRequest)

	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, validBody)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	const canonicalWeek = "Mo: 09:00-12:00, 13:00-17:00; Tu: 22:00-00:00; We: 00:00-02:00, 09:00-17:00; Th: closed; Fr: 00:00-00:00; Sa: 10:00-18:00; Su: 12:00-20:00"
	assertNullableString(t, "canonical opening hours", current.OpeningHours, canonicalWeek)
	if len(current.OpeningHoursRules) != 9 {
		t.Fatalf("normalized response rule count = %d, want 9", len(current.OpeningHoursRules))
	}
	overnightPart := current.OpeningHoursRules[3]
	if overnightPart.Weekday != 2 || overnightPart.OpensAt == nil || overnightPart.ClosesAt == nil ||
		*overnightPart.OpensAt != "00:00" || *overnightPart.ClosesAt != "02:00" {
		t.Fatalf("unexpected overnight response rule: weekday=%d opens=%v closes=%v", overnightPart.Weekday, overnightPart.OpensAt, overnightPart.ClosesAt)
	}
	if !current.OpeningHoursRules[5].IsClosed {
		t.Fatalf("closed weekday was not preserved: %#v", current.OpeningHoursRules[5])
	}
	var ruleCount int
	if err := pool.QueryRow(ctx, `SELECT opening_hours_origin, count(*) FROM auto_service_points s LEFT JOIN auto_service_point_opening_hours oh ON oh.point_id = s.id WHERE s.id = $1::uuid GROUP BY s.id`, pointID).Scan(&origin, &ruleCount); err != nil {
		t.Fatal(err)
	}
	if origin != "manual" || ruleCount != 9 {
		t.Fatalf("structured patch origin/rule count = %q/%d, want manual/9", origin, ruleCount)
	}
	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, validBody)
	assertStatus(t, status, body, http.StatusConflict)

	for _, url := range []string{
		server.URL + "/api/v1/auto-service-points/" + pointID,
		server.URL + "/api/v1/auto-service-points?q=structured-hours-integration",
	} {
		status, body = apiRequest(client, http.MethodGet, url, "", nil)
		assertStatus(t, status, body, http.StatusOK)
		if url == server.URL+"/api/v1/auto-service-points/"+pointID {
			var publicPoint cabinetPoint
			decodeJSON(t, body, &publicPoint)
			assertNullableString(t, "public canonical hours", publicPoint.OpeningHours, canonicalWeek)
			if len(publicPoint.OpeningHoursRules) != 9 {
				t.Fatalf("public detail rules: %s", body)
			}
		} else {
			var list struct {
				Items []cabinetPoint `json:"items"`
			}
			decodeJSON(t, body, &list)
			found := false
			for _, item := range list.Items {
				if item.ID == pointID {
					found = len(item.OpeningHoursRules) == 9
					assertNullableString(t, "public list canonical hours", item.OpeningHours, canonicalWeek)
				}
			}
			if !found {
				t.Fatalf("public list rules: %s", body)
			}
		}
	}

	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, pointPatch(current.UpdatedAt, `"opening_hours":"  Legacy raw again  "`))
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	assertNullableString(t, "legacy replacement", current.OpeningHours, "Legacy raw again")
	if len(current.OpeningHoursRules) != 0 {
		t.Fatalf("legacy replacement did not clear rules: %#v", current.OpeningHoursRules)
	}
	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, pointPatch(current.UpdatedAt, `"opening_hours":"  "`))
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	if current.OpeningHours != nil || len(current.OpeningHoursRules) != 0 {
		t.Fatalf("empty legacy hours did not clear both representations: %s", body)
	}

	fullWeek := integrationFullOpeningWeek()
	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, openingRulesPatch(t, current.UpdatedAt, fullWeek))
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	assertNullableString(t, "24/7 canonical hours", current.OpeningHours, "24/7")
	status, body = apiRequest(client, http.MethodPatch, ownerURL, owner.token, []byte(`{"updated_at":`+mustJSONString(current.UpdatedAt.Format(time.RFC3339Nano))+`,"opening_hours_rules":null}`))
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	if current.OpeningHours != nil || len(current.OpeningHoursRules) != 0 {
		t.Fatalf("null rules did not clear structured and legacy hours: %s", body)
	}

	status, body = apiRequest(client, http.MethodPatch, adminURL, admin.token, openingRulesPatch(t, current.UpdatedAt, fullWeek))
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	assertNullableString(t, "admin 24/7 canonical hours", current.OpeningHours, "24/7")

	raceBase := current.UpdatedAt
	weekA := integrationFullOpeningWeek()
	weekA[5] = testOpenRule(5, "09:00", "17:00")
	weekB := integrationFullOpeningWeek()
	weekB[5] = testOpenRule(5, "10:00", "18:00")
	raceStatuses := runPatchRace(client, adminURL, admin.token,
		openingRulesPatch(t, raceBase, weekA), openingRulesPatch(t, raceBase, weekB))
	assertOptimisticRace(t, raceStatuses)
	current = getPoint()
	if current.OpeningHours == nil || (*current.OpeningHours != "24/7" &&
		*current.OpeningHours != "Mo: 00:00-00:00; Tu: 00:00-00:00; We: 00:00-00:00; Th: 00:00-00:00; Fr: 00:00-00:00; Sa: 09:00-17:00; Su: 00:00-00:00" &&
		*current.OpeningHours != "Mo: 00:00-00:00; Tu: 00:00-00:00; We: 00:00-00:00; Th: 00:00-00:00; Fr: 00:00-00:00; Sa: 10:00-18:00; Su: 00:00-00:00") {
		t.Fatalf("concurrent structured replacement produced unexpected hours: %v", current.OpeningHours)
	}
}

func testOpenRule(weekday int, opens, closes string) openinghours.Rule {
	return openinghours.Rule{Weekday: weekday, OpensAt: &opens, ClosesAt: &closes}
}

func integrationOpeningWeek() []openinghours.Rule {
	return []openinghours.Rule{
		testOpenRule(0, "09:00", "12:00"), testOpenRule(0, "13:00", "17:00"),
		testOpenRule(1, "22:00", "02:00"), testOpenRule(2, "09:00", "17:00"),
		{Weekday: 3, IsClosed: true}, testOpenRule(4, "00:00", "00:00"),
		testOpenRule(5, "10:00", "18:00"), testOpenRule(6, "12:00", "20:00"),
	}
}

func integrationFullOpeningWeek() []openinghours.Rule {
	rules := make([]openinghours.Rule, 0, 7)
	for weekday := range 7 {
		rules = append(rules, testOpenRule(weekday, "00:00", "00:00"))
	}
	return rules
}

func openingRulesPatch(t *testing.T, updatedAt time.Time, rules []openinghours.Rule) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"updated_at": updatedAt.Format(time.RFC3339Nano), "opening_hours_rules": rules,
	})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func mustJSONString(value string) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}
