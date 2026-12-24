package serviceprofile_test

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
	"pasat/apps/api/internal/openinghours"
)

const integrationSecret = "serviceprofile-integration-test-secret-at-least-32-bytes"

type actor struct {
	id    string
	token string
}

type cabinetPoint struct {
	ID                 string              `json:"id"`
	Name               string              `json:"name"`
	NameRU             *string             `json:"name_ru"`
	Category           string              `json:"category"`
	Brand              *string             `json:"brand"`
	Phone              *string             `json:"phone"`
	Website            *string             `json:"website"`
	ImageURL           *string             `json:"image_url"`
	OpeningHours       *string             `json:"opening_hours"`
	OpeningHoursRules  []openinghours.Rule `json:"opening_hours_rules"`
	Description        *string             `json:"description"`
	PriceCategory      *string             `json:"price_category"`
	BookingMode        string              `json:"booking_mode"`
	ClaimStatus        string              `json:"claim_status"`
	VerificationStatus string              `json:"verification_status"`
	MembershipRole     string              `json:"membership_role"`
	IsActive           bool                `json:"is_active"`
	UpdatedAt          time.Time           `json:"updated_at"`
	Tags               []struct {
		Kind string `json:"kind"`
		Slug string `json:"slug"`
	} `json:"tags"`
}

type pointTag struct {
	Status      string  `json:"status"`
	RequestedBy *string `json:"requested_by"`
	Evidence    struct {
		URL     string `json:"url"`
		Comment string `json:"comment"`
	} `json:"evidence"`
	VerifiedBy      *string    `json:"verified_by"`
	VerifiedAt      *time.Time `json:"verified_at"`
	RejectionReason string     `json:"rejection_reason"`
	Tag             struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
	} `json:"tag"`
}

type adminTagRequest struct {
	Point struct {
		ID       string `json:"id"`
		IsActive bool   `json:"is_active"`
	} `json:"point"`
	Requester *struct {
		ID string `json:"id"`
	} `json:"requester"`
	Tag struct {
		ID string `json:"id"`
	} `json:"tag"`
	Status          string `json:"status"`
	RejectionReason string `json:"rejection_reason"`
	Evidence        struct {
		URL     string `json:"url"`
		Comment string `json:"comment"`
	} `json:"evidence"`
}

type claimResponse struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Version int    `json:"version"`
}

func TestServiceProfileHTTPScenarios(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run PostgreSQL HTTP integration scenarios")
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

	var pointIDs, tagIDs, userIDs []string
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if len(pointIDs) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = ANY($1::uuid[])`, pointIDs); err != nil {
				t.Errorf("clean up test points: %v", err)
			}
		}
		if len(tagIDs) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM tags WHERE id = ANY($1::uuid[])`, tagIDs); err != nil {
				t.Errorf("clean up test tags: %v", err)
			}
		}
		if len(userIDs) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, userIDs); err != nil {
				t.Errorf("clean up test users: %v", err)
			}
		}
	})

	pointID := createPoint(t, pool, "serviceprofile-integration")
	pointIDs = append(pointIDs, pointID)
	tokens := auth.NewTokenManager(integrationSecret)
	newActor := func(role string) actor {
		t.Helper()
		item := createActor(t, pool, tokens, role, len(userIDs))
		userIDs = append(userIDs, item.id)
		return item
	}
	owner := newActor("service_staff")
	manager := newActor("service_staff")
	staff := newActor("service_staff")
	outsider := newActor("service_staff")
	admin := newActor("admin")
	addMembership(t, pool, pointID, owner.id, "owner")
	addMembership(t, pool, pointID, manager.id, "manager")
	addMembership(t, pool, pointID, staff.id, "staff")

	newTag := func(kind, slug string, active bool) string {
		t.Helper()
		id := createTag(t, pool, kind, slug, active)
		tagIDs = append(tagIDs, id)
		return id
	}
	approvedTag := newTag("specialization", "sp-approved", true)
	unusedTag := newTag("specialization", "sp-unused", true)
	rejectedTag := newTag("specialization", "sp-rejected", true)
	inactivePointTag := newTag("specialization", "sp-inactive-point", true)
	inactiveDecisionTag := newTag("specialization", "sp-inactive-decision", true)
	inactiveTag := newTag("specialization", "sp-inactive-request", false)
	featureTag := newTag("feature", "sp-feature", true)
	vehicleMakeTag := newTag("vehicle_make", "sp-vehicle-make", true)

	cfg := &config.Config{
		DatabaseURL: databaseURL, AllowedOrigins: []string{"http://localhost"},
		Environment: "test", AuthTokenSecret: integrationSecret, SearchWeights: config.DefaultSearchWeights(),
	}
	e := httpserver.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool)
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	client := server.Client()

	status, body := apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/specialization-tags", owner.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	var availableTags struct {
		Items []struct {
			ID       string `json:"id"`
			Kind     string `json:"kind"`
			Slug     string `json:"slug"`
			NameRU   string `json:"name_ru"`
			IsActive bool   `json:"is_active"`
		} `json:"items"`
	}
	decodeJSON(t, body, &availableTags)
	expectedTagOrder := []string{approvedTag, inactiveDecisionTag, inactivePointTag, rejectedTag, unusedTag}
	expectedTagIndexes := make(map[string]int, len(expectedTagOrder))
	for index, id := range expectedTagOrder {
		expectedTagIndexes[id] = index
	}
	actualTagOrder := make([]string, 0, len(expectedTagOrder))
	for _, item := range availableTags.Items {
		if _, ok := expectedTagIndexes[item.ID]; !ok {
			continue
		}
		if item.Kind != "specialization" || !item.IsActive || item.Slug != item.NameRU {
			t.Fatalf("invalid cabinet specialization tag: %s", body)
		}
		actualTagOrder = append(actualTagOrder, item.ID)
	}
	if len(actualTagOrder) != len(expectedTagOrder) {
		t.Fatalf("active unused specialization is missing; inactive/other kinds must be excluded: %s", body)
	}
	for index, id := range actualTagOrder {
		if id != expectedTagOrder[index] {
			t.Fatalf("specialization tags are not sorted by name_ru,slug: %s", body)
		}
	}
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/specialization-tags", "", nil)
	assertStatus(t, status, body, http.StatusUnauthorized)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/vehicle-makes", owner.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &availableTags)
	makeFound := false
	for _, item := range availableTags.Items {
		if item.ID == vehicleMakeTag {
			makeFound = item.Kind == "vehicle_make" && item.IsActive
		}
	}
	if !makeFound {
		t.Fatalf("active vehicle make is missing from cabinet dictionary: %s", body)
	}

	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points", owner.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	var pointList struct {
		Items []cabinetPoint `json:"items"`
	}
	decodeJSON(t, body, &pointList)
	if len(pointList.Items) != 1 || pointList.Items[0].ID != pointID || pointList.Items[0].MembershipRole != "owner" {
		t.Fatalf("unexpected owner cabinet list: %s", body)
	}
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/"+pointID, manager.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points", staff.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/"+pointID, outsider.token, nil)
	assertStatus(t, status, body, http.StatusNotFound)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/00000000-0000-0000-0000-000000000001", owner.token, nil)
	assertStatus(t, status, body, http.StatusNotFound)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points", "", nil)
	assertStatus(t, status, body, http.StatusUnauthorized)

	patch := pointPatch(pointList.Items[0].UpdatedAt, `"phone":"+48 501 112 233","website":"HTTPS://Example.COM:443/docs","opening_hours":" Mo-Fr 09:00-18:00 ","description":" Первое описание "`)
	status, body = apiRequest(client, http.MethodPatch, server.URL+"/api/v1/service/points/"+pointID, owner.token, patch)
	assertStatus(t, status, body, http.StatusOK)
	var updated cabinetPoint
	decodeJSON(t, body, &updated)
	assertNullableString(t, "phone", updated.Phone, "+48501112233")
	assertNullableString(t, "website", updated.Website, "https://example.com/docs")
	assertNullableString(t, "opening hours", updated.OpeningHours, "Mo-Fr 09:00-18:00")
	assertNullableString(t, "description", updated.Description, "Первое описание")

	managerPatch := pointPatch(updated.UpdatedAt, `"description":"Обновлено менеджером","website":null`)
	status, body = apiRequest(client, http.MethodPatch, server.URL+"/api/v1/service/points/"+pointID, manager.token, managerPatch)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &updated)
	assertNullableString(t, "phone after partial patch", updated.Phone, "+48501112233")
	assertNullableString(t, "opening hours after partial patch", updated.OpeningHours, "Mo-Fr 09:00-18:00")
	assertNullableString(t, "manager description", updated.Description, "Обновлено менеджером")
	if updated.Website != nil {
		t.Fatalf("website was not cleared: %s", body)
	}
	status, body = apiRequest(client, http.MethodPatch, server.URL+"/api/v1/service/points/"+pointID, manager.token, managerPatch)
	assertStatus(t, status, body, http.StatusConflict)
	for _, invalid := range [][]byte{
		pointPatch(updated.UpdatedAt, `"phone":"291112233"`),
		pointPatch(updated.UpdatedAt, `"website":"ftp://example.com"`),
		[]byte(fmt.Sprintf(`{"updated_at":%q,"claim_status":"claimed"}`, updated.UpdatedAt.Format(time.RFC3339Nano))),
		[]byte(`{}`),
		[]byte(`{"description":"missing version"}`),
		[]byte(`{"updated_at":"not-a-time","description":"invalid version"}`),
	} {
		status, body = apiRequest(client, http.MethodPatch, server.URL+"/api/v1/service/points/"+pointID, owner.token, invalid)
		assertStatus(t, status, body, http.StatusBadRequest)
	}
	status, body = apiRequest(client, http.MethodPatch, server.URL+"/api/v1/service/points/"+pointID, staff.token, pointPatch(updated.UpdatedAt, `"description":"Updated by staff"`))
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &updated)
	assertNullableString(t, "staff description", updated.Description, "Updated by staff")
	status, body = apiRequest(client, http.MethodPatch, server.URL+"/api/v1/service/points/"+pointID, outsider.token, pointPatch(updated.UpdatedAt, `"description":"forbidden"`))
	assertStatus(t, status, body, http.StatusNotFound)

	adminPointURL := server.URL + "/api/v1/admin/service-points/" + pointID
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+pointID, "", nil)
	assertStatus(t, status, body, http.StatusOK)
	var adminBase cabinetPoint
	decodeJSON(t, body, &adminBase)
	if adminBase.UpdatedAt.IsZero() {
		t.Fatalf("public admin initial form response has no updated_at: %s", body)
	}
	adminPatch := pointPatch(adminBase.UpdatedAt, `"name":"  Normalized service  ","name_ru":"  Название сервиса  ","category":" car_wash ","brand":"  Test brand  ","phone":"0048 504 445 566","website":"HTTP://Example.COM:80/admin","opening_hours":"  Tu-Su 10:00-20:00  ","description":"  Изменено администратором  ","price_category":" premium "`)
	status, body = apiRequest(client, http.MethodPatch, adminPointURL, manager.token, adminPatch)
	assertStatus(t, status, body, http.StatusForbidden)
	status, body = apiRequest(client, http.MethodPatch, adminPointURL, "", adminPatch)
	assertStatus(t, status, body, http.StatusUnauthorized)
	status, body = apiRequest(client, http.MethodPatch, server.URL+"/api/v1/admin/service-points/00000000-0000-0000-0000-000000000001", admin.token, pointPatch(updated.UpdatedAt, `"name":"Missing"`))
	assertStatus(t, status, body, http.StatusNotFound)
	for _, invalid := range [][]byte{
		[]byte(`{}`),
		pointPatch(updated.UpdatedAt, `"name":"   "`),
		pointPatch(updated.UpdatedAt, `"name":null`),
		pointPatch(updated.UpdatedAt, `"category":null,"description":"valid"`),
		pointPatch(updated.UpdatedAt, `"category":"unknown"`),
		pointPatch(updated.UpdatedAt, `"price_category":"luxury"`),
		pointPatch(updated.UpdatedAt, `"phone":"291112233"`),
		pointPatch(updated.UpdatedAt, `"website":"ftp://example.com"`),
		[]byte(fmt.Sprintf(`{"updated_at":%q,"name":"Changed","claim_status":"claimed"}`, updated.UpdatedAt.Format(time.RFC3339Nano))),
		[]byte(fmt.Sprintf(`{"updated_at":%q,"booking_mode":"slots"}`, updated.UpdatedAt.Format(time.RFC3339Nano))),
		[]byte(fmt.Sprintf(`{"updated_at":%q,"name":"first"}{"name":"second"}`, updated.UpdatedAt.Format(time.RFC3339Nano))),
		[]byte(`{"name":"missing version"}`),
	} {
		status, body = apiRequest(client, http.MethodPatch, adminPointURL, admin.token, invalid)
		assertStatus(t, status, body, http.StatusBadRequest)
	}
	status, body = apiRequest(client, http.MethodPatch, adminPointURL, admin.token, adminPatch)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &updated)
	if updated.Name != "Normalized service" || updated.Category != "car_wash" {
		t.Fatalf("admin name/category normalization failed: %s", body)
	}
	assertNullableString(t, "admin name_ru", updated.NameRU, "Название сервиса")
	assertNullableString(t, "admin brand", updated.Brand, "Test brand")
	assertNullableString(t, "admin phone", updated.Phone, "+48504445566")
	assertNullableString(t, "admin website", updated.Website, "http://example.com/admin")
	assertNullableString(t, "admin opening hours", updated.OpeningHours, "Tu-Su 10:00-20:00")
	assertNullableString(t, "admin description", updated.Description, "Изменено администратором")
	assertNullableString(t, "admin price category", updated.PriceCategory, "premium")
	if updated.BookingMode != "none" || updated.ClaimStatus != "unclaimed" || updated.VerificationStatus != "unverified" {
		t.Fatalf("admin patch changed protected point fields: %s", body)
	}
	var rawAdminPoint map[string]any
	decodeJSON(t, body, &rawAdminPoint)
	if _, exists := rawAdminPoint["membership_role"]; exists {
		t.Fatalf("admin response unexpectedly contains a membership role: %s", body)
	}

	adminPartialPatch := pointPatch(updated.UpdatedAt, `"description":"  Только описание  ","name_ru":null,"brand":"","price_category":null`)
	status, body = apiRequest(client, http.MethodPatch, adminPointURL, admin.token, adminPartialPatch)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &updated)
	if updated.Name != "Normalized service" || updated.Category != "car_wash" {
		t.Fatalf("partial admin patch changed name/category: %s", body)
	}
	assertNullableString(t, "phone after admin partial patch", updated.Phone, "+48504445566")
	assertNullableString(t, "website after admin partial patch", updated.Website, "http://example.com/admin")
	assertNullableString(t, "opening hours after admin partial patch", updated.OpeningHours, "Tu-Su 10:00-20:00")
	assertNullableString(t, "description after admin partial patch", updated.Description, "Только описание")
	if updated.NameRU != nil || updated.Brand != nil || updated.PriceCategory != nil {
		t.Fatalf("nullable admin fields were not cleared: %s", body)
	}
	status, body = apiRequest(client, http.MethodPatch, adminPointURL, admin.token, adminPartialPatch)
	assertStatus(t, status, body, http.StatusConflict)

	ownerRaceBase := updated.UpdatedAt
	ownerRaceA := pointPatch(ownerRaceBase, `"description":"Owner race A"`)
	ownerRaceB := pointPatch(ownerRaceBase, `"description":"Owner race B"`)
	raceStatuses := runPatchRace(client, server.URL+"/api/v1/service/points/"+pointID, owner.token, ownerRaceA, ownerRaceB)
	assertOptimisticRace(t, raceStatuses)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/"+pointID, owner.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &updated)
	if updated.Description == nil || (*updated.Description != "Owner race A" && *updated.Description != "Owner race B") || !updated.UpdatedAt.After(ownerRaceBase) {
		t.Fatalf("owner concurrent patch did not preserve exactly one winning update: %s", body)
	}
	status, body = apiRequest(client, http.MethodPatch, server.URL+"/api/v1/service/points/"+pointID, owner.token, ownerRaceA)
	assertStatus(t, status, body, http.StatusConflict)

	adminRaceBase := updated.UpdatedAt
	adminRaceA := pointPatch(adminRaceBase, `"description":"Admin race A"`)
	adminRaceB := pointPatch(adminRaceBase, `"description":"Admin race B"`)
	raceStatuses = runPatchRace(client, adminPointURL, admin.token, adminRaceA, adminRaceB)
	assertOptimisticRace(t, raceStatuses)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/"+pointID, owner.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &updated)
	if updated.Description == nil || (*updated.Description != "Admin race A" && *updated.Description != "Admin race B") || !updated.UpdatedAt.After(adminRaceBase) {
		t.Fatalf("admin concurrent patch did not preserve exactly one winning update: %s", body)
	}
	status, body = apiRequest(client, http.MethodPatch, adminPointURL, admin.token, adminRaceA)
	assertStatus(t, status, body, http.StatusConflict)

	newTagRequest := func(url, comment string) []byte {
		return []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":%q,"comment":%q}}`, approvedTag, url, comment))
	}
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, newTagRequest("HTTPS://Example.com:443/proof", "Company specialization page"))
	assertStatus(t, status, body, http.StatusCreated)
	var requested pointTag
	decodeJSON(t, body, &requested)
	if requested.Status != "pending" || requested.Evidence.URL != "https://example.com/proof" {
		t.Fatalf("unexpected created tag request: %s", body)
	}
	pendingBody := body
	repeat := []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":"https://other.example/proof","comment":"Replacement must not win"}}`, approvedTag))
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", manager.token, repeat)
	assertStatus(t, status, body, http.StatusOK)
	if !bytes.Equal(pendingBody, body) {
		t.Fatalf("pending retry changed the original request:\nfirst: %s\nretry: %s", pendingBody, body)
	}
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", staff.token, repeat)
	assertStatus(t, status, body, http.StatusOK)
	if !bytes.Equal(pendingBody, body) {
		t.Fatalf("staff pending retry changed the original request:\nfirst: %s\nretry: %s", pendingBody, body)
	}
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", outsider.token, repeat)
	assertStatus(t, status, body, http.StatusNotFound)
	for _, tagID := range []string{inactiveTag, featureTag} {
		input := []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":"https://example.com/proof","comment":"Useful proof"}}`, tagID))
		status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, input)
		assertStatus(t, status, body, http.StatusNotFound)
	}
	invalidEvidence := []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":"javascript:alert(1)","comment":"Bad proof"}}`, approvedTag))
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, invalidEvidence)
	assertStatus(t, status, body, http.StatusBadRequest)
	// Use a fresh pair to verify malformed evidence is rejected without creating it.
	invalidEvidence = []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":"javascript:alert(1)","comment":"Bad proof"}}`, rejectedTag))
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, invalidEvidence)
	assertStatus(t, status, body, http.StatusBadRequest)

	publicURL := server.URL + "/api/v1/auto-service-points/" + pointID
	status, body = apiRequest(client, http.MethodGet, publicURL, "", nil)
	assertStatus(t, status, body, http.StatusOK)
	var publicPoint cabinetPoint
	decodeJSON(t, body, &publicPoint)
	if len(publicPoint.Tags) != 1 || publicPoint.Tags[0].Slug != "sp-approved" {
		t.Fatalf("skeleton catalog must expose the pending tag: %s", body)
	}
	if publicPoint.UpdatedAt.IsZero() || !publicPoint.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Fatalf("public detail does not expose the current optimistic-locking version: %s", body)
	}
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points?q=Normalized%20service", "", nil)
	assertStatus(t, status, body, http.StatusOK)
	var publicList struct {
		Items []cabinetPoint `json:"items"`
	}
	decodeJSON(t, body, &publicList)
	publicListFound := false
	for _, item := range publicList.Items {
		if item.ID == pointID {
			publicListFound = !item.UpdatedAt.IsZero() && item.UpdatedAt.Equal(updated.UpdatedAt)
		}
	}
	if !publicListFound {
		t.Fatalf("public list does not expose the current optimistic-locking version: %s", body)
	}

	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/admin/tag-requests?status=pending", manager.token, nil)
	assertStatus(t, status, body, http.StatusForbidden)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/admin/tag-requests?status=pending", admin.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	var adminList struct {
		Items []adminTagRequest `json:"items"`
	}
	decodeJSON(t, body, &adminList)
	found := false
	for _, item := range adminList.Items {
		if item.Point.ID == pointID && item.Tag.ID == approvedTag {
			found = item.Requester != nil && item.Requester.ID == owner.id && item.Evidence.Comment == "Company specialization page"
		}
	}
	if !found {
		t.Fatalf("admin queue does not contain complete test request: %s", body)
	}

	approveURL := server.URL + "/api/v1/admin/tag-requests/" + pointID + "/" + approvedTag + "/approve"
	raceStatuses = runDecisionRace(client, approveURL, admin.token)
	if !((raceStatuses[0] == http.StatusOK && raceStatuses[1] == http.StatusConflict) ||
		(raceStatuses[1] == http.StatusOK && raceStatuses[0] == http.StatusConflict)) {
		t.Fatalf("decision race returned %v, want one 200 and one 409", raceStatuses)
	}
	status, body = apiRequest(client, http.MethodPost, approveURL, admin.token, nil)
	assertStatus(t, status, body, http.StatusConflict)
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, newTagRequest("https://example.com/new", "Verified cannot be requested"))
	assertStatus(t, status, body, http.StatusConflict)
	status, body = apiRequest(client, http.MethodGet, publicURL, "", nil)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &publicPoint)
	if len(publicPoint.Tags) != 1 || publicPoint.Tags[0].Slug != "sp-approved" {
		t.Fatalf("approved tag is not publicly visible: %s", body)
	}

	makeRequest := []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":"https://example.com/makes","comment":"Supported vehicle makes"}}`, vehicleMakeTag))
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, makeRequest)
	assertStatus(t, status, body, http.StatusCreated)
	approveMakeURL := server.URL + "/api/v1/admin/tag-requests/" + pointID + "/" + vehicleMakeTag + "/approve"
	status, body = apiRequest(client, http.MethodPost, approveMakeURL, admin.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	status, body = apiRequest(client, http.MethodGet, publicURL, "", nil)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &publicPoint)
	makeFound = false
	for _, tag := range publicPoint.Tags {
		if tag.Slug == "sp-vehicle-make" {
			makeFound = tag.Kind == "vehicle_make"
		}
	}
	if !makeFound {
		t.Fatalf("approved vehicle make is not publicly visible with its kind: %s", body)
	}

	createRejected := []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":"https://example.com/rejected","comment":"Initial evidence"}}`, rejectedTag))
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, createRejected)
	assertStatus(t, status, body, http.StatusCreated)
	rejectURL := server.URL + "/api/v1/admin/tag-requests/" + pointID + "/" + rejectedTag + "/reject"
	status, body = apiRequest(client, http.MethodPost, rejectURL, admin.token, []byte(`{}`))
	assertStatus(t, status, body, http.StatusBadRequest)
	status, body = apiRequest(client, http.MethodPost, rejectURL, admin.token, []byte(`{"reason":"Evidence does not prove this specialization"}`))
	assertStatus(t, status, body, http.StatusOK)
	var decided adminTagRequest
	decodeJSON(t, body, &decided)
	if decided.Status != "rejected" || decided.RejectionReason == "" {
		t.Fatalf("rejection was not returned correctly: %s", body)
	}
	status, body = apiRequest(client, http.MethodPost, rejectURL, admin.token, []byte(`{"reason":"Repeated"}`))
	assertStatus(t, status, body, http.StatusConflict)
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	var rejectedList struct {
		Items []pointTag `json:"items"`
	}
	decodeJSON(t, body, &rejectedList)
	rejectedVisible := false
	for _, item := range rejectedList.Items {
		if item.Tag.ID == rejectedTag {
			rejectedVisible = item.Status == "rejected" && item.RejectionReason == "Evidence does not prove this specialization"
		}
	}
	if !rejectedVisible {
		t.Fatalf("rejected status/reason is not visible to the service: %s", body)
	}

	resubmit := []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":"https://example.com/new-evidence","comment":"New manager evidence"}}`, rejectedTag))
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", manager.token, resubmit)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &requested)
	if requested.Status != "pending" || requested.RequestedBy == nil || *requested.RequestedBy != manager.id ||
		requested.VerifiedBy != nil || requested.VerifiedAt != nil || requested.RejectionReason != "" ||
		requested.Evidence.Comment != "New manager evidence" {
		t.Fatalf("rejected request was not reset atomically: %s", body)
	}
	approveRejectedURL := server.URL + "/api/v1/admin/tag-requests/" + pointID + "/" + rejectedTag + "/approve"
	status, body = apiRequest(client, http.MethodPost, approveRejectedURL, admin.token, nil)
	assertStatus(t, status, body, http.StatusOK)

	createPending := func(tagID string) {
		t.Helper()
		input := []byte(fmt.Sprintf(`{"tag_id":%q,"evidence":{"url":"https://example.com/proof","comment":"Moderation guard proof"}}`, tagID))
		status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/service/points/"+pointID+"/tags", owner.token, input)
		assertStatus(t, status, body, http.StatusCreated)
	}
	createPending(inactivePointTag)
	if _, err := pool.Exec(ctx, `UPDATE auto_service_points SET is_active = false WHERE id = $1::uuid`, pointID); err != nil {
		t.Fatal(err)
	}
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/admin/tag-requests/"+pointID+"/"+inactivePointTag+"/approve", admin.token, nil)
	assertStatus(t, status, body, http.StatusConflict)
	if _, err := pool.Exec(ctx, `UPDATE auto_service_points SET is_active = true WHERE id = $1::uuid`, pointID); err != nil {
		t.Fatal(err)
	}
	createPending(inactiveDecisionTag)
	if _, err := pool.Exec(ctx, `UPDATE tags SET is_active = false WHERE id = $1::uuid`, inactiveDecisionTag); err != nil {
		t.Fatal(err)
	}
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/admin/tag-requests/"+pointID+"/"+inactiveDecisionTag+"/approve", admin.token, nil)
	assertStatus(t, status, body, http.StatusConflict)

	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/"+pointID+"/tags", staff.token, nil)
	assertStatus(t, status, body, http.StatusOK)
	var ownTags struct {
		Items []pointTag `json:"items"`
	}
	decodeJSON(t, body, &ownTags)
	statuses := make(map[string]string)
	for _, item := range ownTags.Items {
		statuses[item.Tag.ID] = item.Status
	}
	if statuses[approvedTag] != "verified" || statuses[rejectedTag] != "verified" || statuses[vehicleMakeTag] != "verified" ||
		statuses[inactivePointTag] != "pending" || statuses[inactiveDecisionTag] != "pending" {
		t.Fatalf("own tag list does not include all expected statuses: %s", body)
	}
	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/service/points/"+pointID+"/tags", outsider.token, nil)
	assertStatus(t, status, body, http.StatusNotFound)

	approvedPointID := createPoint(t, pool, "claim-approved-integration")
	rejectedPointID := createPoint(t, pool, "claim-rejected-integration")
	pointIDs = append(pointIDs, approvedPointID, rejectedPointID)
	approvedClaimant := newActor("service_staff")
	rejectedClaimant := newActor("service_staff")
	createClaim := func(pointID, token string) claimResponse {
		t.Helper()
		status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/auto-service-points/"+pointID+"/claims", token, []byte(`{"verification_method":"manual","comment":"Integration verification"}`))
		assertStatus(t, status, body, http.StatusCreated)
		var claim claimResponse
		decodeJSON(t, body, &claim)
		return claim
	}
	approvedClaim := createClaim(approvedPointID, approvedClaimant.token)
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/admin/claims/"+approvedClaim.ID+"/approve", admin.token, []byte(`{"version":1,"comment":"Verified manually"}`))
	assertStatus(t, status, body, http.StatusOK)
	var claimStatus, verificationStatus string
	if err := pool.QueryRow(ctx, `SELECT claim_status, verification_status FROM auto_service_points WHERE id = $1::uuid`, approvedPointID).Scan(&claimStatus, &verificationStatus); err != nil {
		t.Fatal(err)
	}
	if claimStatus != "claimed" || verificationStatus != "verified" {
		t.Fatalf("approved claim statuses = %q/%q, want claimed/verified", claimStatus, verificationStatus)
	}

	rejectedClaim := createClaim(rejectedPointID, rejectedClaimant.token)
	status, body = apiRequest(client, http.MethodPost, server.URL+"/api/v1/admin/claims/"+rejectedClaim.ID+"/reject", admin.token, []byte(`{"version":1,"comment":"Insufficient evidence"}`))
	assertStatus(t, status, body, http.StatusOK)
	if err := pool.QueryRow(ctx, `SELECT claim_status, verification_status FROM auto_service_points WHERE id = $1::uuid`, rejectedPointID).Scan(&claimStatus, &verificationStatus); err != nil {
		t.Fatal(err)
	}
	if claimStatus != "unclaimed" || verificationStatus != "unverified" {
		t.Fatalf("rejected claim statuses = %q/%q, want unclaimed/unverified", claimStatus, verificationStatus)
	}
}

func createPoint(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var id string
	err := pool.QueryRow(context.Background(), `
		INSERT INTO auto_service_points (name, category, location, address)
		VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography, 'Integration test')
		RETURNING id::text
	`, name).Scan(&id)
	if err != nil {
		t.Fatalf("create test point: %v", err)
	}
	return id
}

func createActor(t *testing.T, pool *pgxpool.Pool, tokens *auth.TokenManager, role string, sequence int) actor {
	t.Helper()
	ctx := context.Background()
	phone := fmt.Sprintf("+48501%06d", (time.Now().UnixNano()/1000+int64(sequence))%10000000)
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (phone, display_name) VALUES ($1, 'Integration test') RETURNING id::text`, phone).Scan(&userID); err != nil {
		t.Fatalf("create test user: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1::uuid, $2)`, userID, role); err != nil {
		t.Fatalf("grant test role: %v", err)
	}
	hash := sha256.Sum256([]byte(userID + "serviceprofile-integration"))
	var sessionID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + interval '1 hour') RETURNING id::text
	`, userID, hash[:]).Scan(&sessionID); err != nil {
		t.Fatalf("create test session: %v", err)
	}
	token, err := tokens.Issue(userID, sessionID, []string{role})
	if err != nil {
		t.Fatalf("issue test token: %v", err)
	}
	return actor{id: userID, token: token}
}

func addMembership(t *testing.T, pool *pgxpool.Pool, pointID, userID, role string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
		VALUES ($1::uuid, $2::uuid, $3)
	`, pointID, userID, role); err != nil {
		t.Fatalf("create test membership: %v", err)
	}
}

func createTag(t *testing.T, pool *pgxpool.Pool, kind, slug string, active bool) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO tags (kind, slug, name_ru, work_level, is_active)
		VALUES ($1, $2, $2, CASE WHEN $1 = 'specialization' THEN 'basic' ELSE NULL END, $3)
		RETURNING id::text
	`, kind, slug, active).Scan(&id); err != nil {
		t.Fatalf("create test tag: %v", err)
	}
	return id
}

func pointPatch(updatedAt time.Time, fields string) []byte {
	return []byte(fmt.Sprintf(`{"updated_at":%q,%s}`, updatedAt.Format(time.RFC3339Nano), fields))
}

func apiRequest(client *http.Client, method, url, token string, body []byte) (int, []byte) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return 0, []byte(err.Error())
	}
	if body != nil {
		req.Header.Set(echoHeaderContentType, "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, []byte(err.Error())
	}
	return resp.StatusCode, responseBody
}

const echoHeaderContentType = "Content-Type"

func assertStatus(t *testing.T, actual int, body []byte, expected int) {
	t.Helper()
	if actual != expected {
		t.Fatalf("HTTP status = %d, want %d; body: %s", actual, expected, body)
	}
}

func decodeJSON(t *testing.T, body []byte, destination any) {
	t.Helper()
	if err := json.Unmarshal(body, destination); err != nil {
		t.Fatalf("decode response %s: %v", body, err)
	}
}

func assertNullableString(t *testing.T, name string, actual *string, expected string) {
	t.Helper()
	if actual == nil || *actual != expected {
		t.Fatalf("%s = %v, want %q", name, actual, expected)
	}
}

func runDecisionRace(client *http.Client, url, token string) [2]int {
	start := make(chan struct{})
	results := make(chan int, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			status, _ := apiRequest(client, http.MethodPost, url, token, nil)
			results <- status
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	return [2]int{<-results, <-results}
}

func runPatchRace(client *http.Client, url, token string, first, second []byte) [2]int {
	start := make(chan struct{})
	results := make(chan int, 2)
	var wg sync.WaitGroup
	for _, body := range [][]byte{first, second} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			status, _ := apiRequest(client, http.MethodPatch, url, token, body)
			results <- status
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	return [2]int{<-results, <-results}
}

func assertOptimisticRace(t *testing.T, statuses [2]int) {
	t.Helper()
	if !((statuses[0] == http.StatusOK && statuses[1] == http.StatusConflict) ||
		(statuses[1] == http.StatusOK && statuses[0] == http.StatusConflict)) {
		t.Fatalf("optimistic-locking race returned %v, want one 200 and one 409", statuses)
	}
}
