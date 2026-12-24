package bookings_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/httpserver"
)

var localPhoneSequence atomic.Uint64

type localFixture struct {
	pointID     string
	serviceID   string
	resourceID  string
	slotIDs     []string
	slotStarts  []time.Time
	phoneValues []string
}

type localResult struct {
	status int
	body   []byte
	err    error
}

func (f *localFixture) phone(t *testing.T) string {
	t.Helper()
	value := fmt.Sprintf("+48%09d", (uint64(time.Now().UnixNano())+localPhoneSequence.Add(1))%1000000000)
	f.phoneValues = append(f.phoneValues, value)
	return value
}

func TestLocalBookingHTTPScenarios(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	client := server.Client()

	status, body := localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=1", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var limitedSlots bookings.SlotsResponse
	decodeLocalJSON(t, body, &limitedSlots)
	if len(limitedSlots.Items) != 1 || len(limitedSlots.Services) != 2 || limitedSlots.TimeZone != "UTC" {
		t.Fatalf("unexpected limited slots response: %s", body)
	}
	status, body = localAPIRequest(client, http.MethodGet, localFixtureSlotsURL(server.URL, fixture), nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var slots bookings.SlotsResponse
	decodeLocalJSON(t, body, &slots)
	if len(slots.Items) != 3 {
		t.Fatalf("past and blocked slots must be hidden, got %d: %s", len(slots.Items), body)
	}
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?from=bad", nil)
	assertLocalStatus(t, status, body, http.StatusBadRequest)

	phone := fixture.phone(t)
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/bookings", map[string]any{
		"slot_id": fixture.slotIDs[0], "service_id": fixture.serviceID,
		"customer_name": "Иван Иванов", "customer_phone": phone[:4] + " (" + phone[4:6] + ") " + phone[6:9] + "-" + phone[9:11] + "-" + phone[11:],
		"vehicle_description": "Volkswagen Passat B3", "comment": "Позвонить заранее",
	})
	assertLocalStatus(t, status, body, http.StatusCreated)
	var booking bookings.Booking
	decodeLocalJSON(t, body, &booking)
	if booking.Status != "confirmed" || booking.CustomerPhone != phone || booking.SlotID != fixture.slotIDs[0] || booking.ClientID == "" {
		t.Fatalf("unexpected created booking: %s", body)
	}
	var roleCount int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM user_roles WHERE user_id = $1::uuid AND role = 'client'`, booking.ClientID).Scan(&roleCount); err != nil || roleCount != 1 {
		t.Fatalf("local client role was not assigned: count=%d err=%v", roleCount, err)
	}

	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/bookings", map[string]any{
		"slot_id": fixture.slotIDs[0], "service_id": fixture.serviceID,
		"customer_name": "Другой Клиент", "customer_phone": fixture.phone(t),
	})
	assertLocalStatus(t, status, body, http.StatusConflict)
	status, body = localAPIRequest(client, http.MethodGet, localFixtureSlotsURL(server.URL, fixture), nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &slots)
	if len(slots.Items) != 2 {
		t.Fatalf("booked slot must disappear from availability: %s", body)
	}

	// A confirmed request occupies the same shared resource intervals as a booking.
	conflictingRequest := createLocalRequest(t, client, server.URL, fixture, fixture.slotStarts[0], fixture.slotStarts[0].Add(time.Hour))
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+conflictingRequest.ID+"/confirm", map[string]any{})
	assertLocalStatus(t, status, body, http.StatusConflict)
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+conflictingRequest.ID+"/reject", map[string]any{"decision_comment": "Время занято"})
	assertLocalStatus(t, status, body, http.StatusOK)
	var decision bookings.BookingRequest
	decodeLocalJSON(t, body, &decision)
	if decision.Status != "rejected" || decision.DecisionComment != "Время занято" {
		t.Fatalf("unexpected reject decision: %s", body)
	}

	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/bookings/"+booking.ID+"/cancel", map[string]any{"reason": "Планы изменились"})
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &booking)
	if booking.Status != "cancelled" || booking.CancelledAt == nil || booking.CancellationReason != "Планы изменились" {
		t.Fatalf("unexpected cancelled booking: %s", body)
	}
	status, body = localAPIRequest(client, http.MethodGet, localFixtureSlotsURL(server.URL, fixture), nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &slots)
	if len(slots.Items) != 3 {
		t.Fatalf("cancellation must release the slot: %s", body)
	}

	proposedRequest := createLocalRequest(t, client, server.URL, fixture, fixture.slotStarts[1], fixture.slotStarts[1].Add(time.Hour))
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+proposedRequest.ID+"/propose-time", map[string]any{
		"starts_at": fixture.slotStarts[2], "ends_at": fixture.slotStarts[2].Add(time.Hour),
		"decision_comment": "Предлагаем другое время",
	})
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &proposedRequest)
	if proposedRequest.Status != "proposed" || proposedRequest.ProposedStartsAt == nil || !proposedRequest.ProposedStartsAt.Equal(fixture.slotStarts[2]) {
		t.Fatalf("unexpected proposed request: %s", body)
	}
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+proposedRequest.ID+"/confirm", map[string]any{})
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &proposedRequest)
	if proposedRequest.Status != "confirmed" || proposedRequest.BookingResourceID != fixture.resourceID ||
		proposedRequest.AgreedStartsAt == nil || !proposedRequest.AgreedStartsAt.Equal(fixture.slotStarts[2]) {
		t.Fatalf("confirm must use proposed time and main resource: %s", body)
	}

	overlapRequest := createLocalRequest(t, client, server.URL, fixture, fixture.slotStarts[2], fixture.slotStarts[2].Add(time.Hour))
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+overlapRequest.ID+"/confirm", map[string]any{})
	assertLocalStatus(t, status, body, http.StatusConflict)
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+overlapRequest.ID+"/cancel", map[string]any{"decision_comment": "Клиент отменил"})
	assertLocalStatus(t, status, body, http.StatusOK)

	explicitRequest := createLocalRequest(t, client, server.URL, fixture, fixture.slotStarts[1], fixture.slotStarts[1].Add(time.Hour))
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+explicitRequest.ID+"/confirm", map[string]any{
		"starts_at": fixture.slotStarts[0], "ends_at": fixture.slotStarts[0].Add(time.Hour),
	})
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &explicitRequest)
	if explicitRequest.AgreedStartsAt == nil || !explicitRequest.AgreedStartsAt.Equal(fixture.slotStarts[0]) {
		t.Fatalf("confirm must prefer explicitly supplied time: %s", body)
	}
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+explicitRequest.ID+"/cancel", map[string]any{"decision_comment": "Отмена после подтверждения"})
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &explicitRequest)
	if explicitRequest.Status != "cancelled" {
		t.Fatalf("confirmed request was not cancelled: %s", body)
	}

	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/local/bookings?point_id="+fixture.pointID, nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var bookingList struct {
		Items []bookings.Booking `json:"items"`
	}
	decodeLocalJSON(t, body, &bookingList)
	if len(bookingList.Items) != 1 || bookingList.Items[0].ID != booking.ID {
		t.Fatalf("unexpected filtered booking list: %s", body)
	}
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/local/booking-requests?point_id="+fixture.pointID, nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var requestList struct {
		Items []bookings.BookingRequest `json:"items"`
	}
	decodeLocalJSON(t, body, &requestList)
	if len(requestList.Items) != 4 {
		t.Fatalf("unexpected filtered request list: %s", body)
	}
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/local/bookings?point_id=00000000-0000-0000-0000-000000000001", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &bookingList)
	if len(bookingList.Items) != 0 {
		t.Fatalf("point filter returned unrelated bookings: %s", body)
	}

	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/bookings/"+booking.ID+"/cancel", map[string]any{"reason": "Повтор"})
	assertLocalStatus(t, status, body, http.StatusConflict)
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests/00000000-0000-0000-0000-000000000001/confirm", map[string]any{})
	assertLocalStatus(t, status, body, http.StatusNotFound)
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/bookings/not-a-uuid/cancel", map[string]any{"reason": "Проверка"})
	assertLocalStatus(t, status, body, http.StatusBadRequest)
}

func TestLocalBookingLazyInitializationAndSlotReplenishment(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	client := server.Client()
	ctx := context.Background()
	fixture := &localFixture{}
	pointIDs := make([]string, 0, 2)

	newPoint := func() string {
		t.Helper()
		var pointID string
		if err := pool.QueryRow(ctx, `
			INSERT INTO auto_service_points (name, category, location, booking_mode)
			VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography, 'none')
			RETURNING id::text
		`, fmt.Sprintf("local-booking-late-point-%d", time.Now().UnixNano())).Scan(&pointID); err != nil {
			t.Fatal(err)
		}
		pointIDs = append(pointIDs, pointID)
		return pointID
	}
	fixture.pointID = newPoint()
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM booking_requests WHERE auto_service_point_id = ANY($1::uuid[])`, pointIDs); err != nil {
			t.Errorf("clean up late-point requests: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM bookings WHERE auto_service_point_id = ANY($1::uuid[])`, pointIDs); err != nil {
			t.Errorf("clean up late-point bookings: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = ANY($1::uuid[])`, pointIDs); err != nil {
			t.Errorf("clean up late points: %v", err)
		}
		if len(fixture.phoneValues) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE phone = ANY($1::text[])`, fixture.phoneValues); err != nil {
				t.Errorf("clean up late-point clients: %v", err)
			}
		}
	})

	if err := pool.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, description, duration_minutes)
		VALUES ($1::uuid, 'Пользовательская услуга', 'Не изменять', 75)
		RETURNING id::text
	`, fixture.pointID).Scan(&fixture.serviceID); err != nil {
		t.Fatal(err)
	}
	var customResourceID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO booking_resources (auto_service_point_id, name, kind)
		VALUES ($1::uuid, 'Пользовательский пост', 'other') RETURNING id::text
	`, fixture.pointID).Scan(&customResourceID); err != nil {
		t.Fatal(err)
	}

	status, body := localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=200", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var slots bookings.SlotsResponse
	decodeLocalJSON(t, body, &slots)
	if len(slots.Items) == 0 || len(slots.Services) != 2 {
		t.Fatalf("late point was not initialized: %s", body)
	}

	var mode string
	if err := pool.QueryRow(ctx, `SELECT booking_mode FROM auto_service_points WHERE id = $1::uuid`, fixture.pointID).Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "both" {
		t.Fatalf("late point booking_mode = %q, want both", mode)
	}
	var baseServices, baseResources, schedules, initialSlotCount int
	if err := pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM services WHERE auto_service_point_id = $1::uuid AND name = 'Обслуживание автомобиля'),
			(SELECT count(*) FROM booking_resources WHERE auto_service_point_id = $1::uuid AND name = 'Основной пост'),
			(SELECT count(*) FROM schedules s JOIN booking_resources r ON r.id = s.booking_resource_id
				WHERE r.auto_service_point_id = $1::uuid AND r.name = 'Основной пост'),
			(SELECT count(*) FROM slots s JOIN booking_resources r ON r.id = s.booking_resource_id
				WHERE r.auto_service_point_id = $1::uuid AND r.name = 'Основной пост')
	`, fixture.pointID).Scan(&baseServices, &baseResources, &schedules, &initialSlotCount); err != nil {
		t.Fatal(err)
	}
	if baseServices != 1 || baseResources != 1 || schedules != 5 || initialSlotCount == 0 {
		t.Fatalf("unexpected lazy seed: services=%d resources=%d schedules=%d slots=%d", baseServices, baseResources, schedules, initialSlotCount)
	}
	var customDuration int
	var customDescription, customResourceName string
	if err := pool.QueryRow(ctx, `SELECT duration_minutes, description FROM services WHERE id = $1::uuid`, fixture.serviceID).Scan(&customDuration, &customDescription); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT name FROM booking_resources WHERE id = $1::uuid`, customResourceID).Scan(&customResourceName); err != nil {
		t.Fatal(err)
	}
	if customDuration != 75 || customDescription != "Не изменять" || customResourceName != "Пользовательский пост" {
		t.Fatal("lazy initialization changed user service or resource")
	}

	// Existing slots are preserved, including their blocked state.
	blockedSlotID := slots.Items[0].ID
	if _, err := pool.Exec(ctx, `UPDATE slots SET is_blocked = true WHERE id = $1::uuid`, blockedSlotID); err != nil {
		t.Fatal(err)
	}
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=200", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var repeatedSlotCount int
	var blocked bool
	if err := pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM slots s JOIN booking_resources r ON r.id = s.booking_resource_id
				WHERE r.auto_service_point_id = $1::uuid AND r.name = 'Основной пост'),
			(SELECT is_blocked FROM slots WHERE id = $2::uuid)
	`, fixture.pointID, blockedSlotID).Scan(&repeatedSlotCount, &blocked); err != nil {
		t.Fatal(err)
	}
	if repeatedSlotCount != initialSlotCount || !blocked {
		t.Fatalf("repeat initialization duplicated or reset slots: before=%d after=%d blocked=%v", initialSlotCount, repeatedSlotCount, blocked)
	}

	// Simulate time passing by removing the tail of the rolling window.
	deleted, err := pool.Exec(ctx, `
		DELETE FROM slots s USING booking_resources r
		WHERE r.id = s.booking_resource_id AND r.auto_service_point_id = $1::uuid
			AND r.name = 'Основной пост'
			AND s.starts_at >= (current_date + 10)::timestamp AT TIME ZONE 'UTC'
	`, fixture.pointID)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.RowsAffected() == 0 {
		t.Fatal("test fixture has no slots at the end of the rolling window")
	}
	status, body = localAPIRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots?limit=200", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var replenishedSlotCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM slots s JOIN booking_resources r ON r.id = s.booking_resource_id
		WHERE r.auto_service_point_id = $1::uuid AND r.name = 'Основной пост'
	`, fixture.pointID).Scan(&replenishedSlotCount); err != nil {
		t.Fatal(err)
	}
	if replenishedSlotCount != initialSlotCount {
		t.Fatalf("rolling window was not replenished: before=%d after=%d", initialSlotCount, replenishedSlotCount)
	}

	// POST booking-requests performs the same initialization without a prior GET.
	requestPointID := newPoint()
	var requestServiceID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes)
		VALUES ($1::uuid, 'Услуга для заявки', 45) RETURNING id::text
	`, requestPointID).Scan(&requestServiceID); err != nil {
		t.Fatal(err)
	}
	startsAt := time.Now().UTC().Add(72 * time.Hour).Truncate(time.Hour)
	status, body = localAPIRequest(client, http.MethodPost, server.URL+"/api/v1/booking-requests", map[string]any{
		"auto_service_point_id": requestPointID, "service_id": requestServiceID,
		"desired_starts_at": startsAt, "desired_ends_at": startsAt.Add(time.Hour),
		"customer_name": "Поздняя Заявка", "customer_phone": fixture.phone(t),
	})
	assertLocalStatus(t, status, body, http.StatusCreated)
	if err := pool.QueryRow(ctx, `
		SELECT p.booking_mode,
			(SELECT count(*) FROM booking_resources r WHERE r.auto_service_point_id = p.id AND r.name = 'Основной пост'),
			(SELECT count(*) FROM slots s JOIN booking_resources r ON r.id = s.booking_resource_id
				WHERE r.auto_service_point_id = p.id AND r.name = 'Основной пост')
		FROM auto_service_points p WHERE p.id = $1::uuid
	`, requestPointID).Scan(&mode, &baseResources, &replenishedSlotCount); err != nil {
		t.Fatal(err)
	}
	if mode != "both" || baseResources != 1 || replenishedSlotCount == 0 {
		t.Fatalf("request did not initialize late point: mode=%s resources=%d slots=%d", mode, baseResources, replenishedSlotCount)
	}
}

func TestLocalBookingCreationAndConfirmationRaces(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	client := server.Client()

	runConcurrently := func(path string, payloads []map[string]any) []localResult {
		t.Helper()
		results := make(chan localResult, len(payloads))
		var wg sync.WaitGroup
		for _, payload := range payloads {
			wg.Add(1)
			go func() {
				defer wg.Done()
				status, body, err := localAPIRequestWithError(client, http.MethodPost, server.URL+path, payload)
				results <- localResult{status: status, body: body, err: err}
			}()
		}
		wg.Wait()
		close(results)
		items := make([]localResult, 0, len(payloads))
		for item := range results {
			if item.err != nil {
				t.Fatal(item.err)
			}
			items = append(items, item)
		}
		return items
	}

	bookingResults := runConcurrently("/api/v1/bookings", []map[string]any{
		{"slot_id": fixture.slotIDs[0], "service_id": fixture.serviceID, "customer_name": "Первый", "customer_phone": fixture.phone(t)},
		{"slot_id": fixture.slotIDs[0], "service_id": fixture.serviceID, "customer_name": "Второй", "customer_phone": fixture.phone(t)},
	})
	assertRaceStatuses(t, bookingResults, http.StatusCreated, http.StatusConflict)
	var confirmedBookings int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM bookings WHERE auto_service_point_id = $1::uuid AND status = 'confirmed'`, fixture.pointID).Scan(&confirmedBookings); err != nil || confirmedBookings != 1 {
		t.Fatalf("race created %d confirmed bookings, err=%v", confirmedBookings, err)
	}

	first := createLocalRequest(t, client, server.URL, fixture, fixture.slotStarts[1], fixture.slotStarts[1].Add(time.Hour))
	second := createLocalRequest(t, client, server.URL, fixture, fixture.slotStarts[1], fixture.slotStarts[1].Add(time.Hour))
	// Start both confirmations together so the shared EXCLUDE constraint decides the winner.
	confirmResults := make([]localResult, 0, 2)
	confirmationPayloads := []struct {
		id string
	}{{id: first.ID}, {id: second.ID}}
	results := make(chan localResult, 2)
	var wg sync.WaitGroup
	for _, item := range confirmationPayloads {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			status, body, err := localAPIRequestWithError(client, http.MethodPost, server.URL+"/api/v1/booking-requests/"+id+"/confirm", map[string]any{})
			results <- localResult{status: status, body: body, err: err}
		}(item.id)
	}
	wg.Wait()
	close(results)
	for item := range results {
		if item.err != nil {
			t.Fatal(item.err)
		}
		confirmResults = append(confirmResults, item)
	}
	assertRaceStatuses(t, confirmResults, http.StatusOK, http.StatusConflict)
	var confirmedRequests int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM booking_requests WHERE auto_service_point_id = $1::uuid AND status = 'confirmed'`, fixture.pointID).Scan(&confirmedRequests); err != nil || confirmedRequests != 1 {
		t.Fatalf("race confirmed %d requests, err=%v", confirmedRequests, err)
	}
}

func localBookingTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run local booking PostgreSQL HTTP scenarios")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("connect to integration database: %v", err)
	}
	return pool
}

func newLocalFixture(t *testing.T, pool *pgxpool.Pool) *localFixture {
	t.Helper()
	ctx := context.Background()
	fixture := &localFixture{}
	if err := pool.QueryRow(ctx, `
		INSERT INTO auto_service_points (name, category, location, booking_mode)
		VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography, 'both')
		RETURNING id::text
	`, fmt.Sprintf("local-booking-test-%d", time.Now().UnixNano())).Scan(&fixture.pointID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO services (auto_service_point_id, name, duration_minutes)
		VALUES ($1::uuid, 'Тестовое обслуживание', 60) RETURNING id::text
	`, fixture.pointID).Scan(&fixture.serviceID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO booking_resources (auto_service_point_id, name, kind)
		VALUES ($1::uuid, 'Основной пост', 'post') RETURNING id::text
	`, fixture.pointID).Scan(&fixture.resourceID); err != nil {
		t.Fatal(err)
	}
	start := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Hour)
	addSlot := func(startsAt time.Time, blocked bool) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO slots (booking_resource_id, time_range, is_blocked)
			VALUES ($1::uuid, tstzrange($2, $3, '[)'), $4) RETURNING id::text
		`, fixture.resourceID, startsAt, startsAt.Add(time.Hour), blocked).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	for index := range 3 {
		fixture.slotStarts = append(fixture.slotStarts, start.Add(time.Duration(index)*time.Hour))
		fixture.slotIDs = append(fixture.slotIDs, addSlot(start.Add(time.Duration(index)*time.Hour), false))
	}
	addSlot(start.Add(3*time.Hour), true)
	addSlot(time.Now().UTC().Add(-2*time.Hour), false)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM booking_requests WHERE auto_service_point_id = $1::uuid`, fixture.pointID); err != nil {
			t.Errorf("clean up booking requests: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM bookings WHERE auto_service_point_id = $1::uuid`, fixture.pointID); err != nil {
			t.Errorf("clean up bookings: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = $1::uuid`, fixture.pointID); err != nil {
			t.Errorf("clean up booking point: %v", err)
		}
		if len(fixture.phoneValues) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE phone = ANY($1::text[])`, fixture.phoneValues); err != nil {
				t.Errorf("clean up local clients: %v", err)
			}
		}
	})
	return fixture
}

func newLocalBookingServer(t *testing.T, pool *pgxpool.Pool) *httptest.Server {
	t.Helper()
	cfg := &config.Config{AllowedOrigins: []string{"http://localhost"}, Environment: "test", AuthTokenSecret: localBookingIntegrationSecret}
	e := httpserver.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool)
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	return server
}

func createLocalRequest(t *testing.T, client *http.Client, baseURL string, fixture *localFixture, startsAt, endsAt time.Time) bookings.BookingRequest {
	t.Helper()
	status, body := localAPIRequest(client, http.MethodPost, baseURL+"/api/v1/booking-requests", map[string]any{
		"auto_service_point_id": fixture.pointID, "service_id": fixture.serviceID,
		"desired_starts_at": startsAt, "desired_ends_at": endsAt,
		"customer_name": "Клиент Заявки", "customer_phone": fixture.phone(t),
		"vehicle_description": "Volkswagen Passat", "comment": "Нужна диагностика",
	})
	assertLocalStatus(t, status, body, http.StatusCreated)
	var item bookings.BookingRequest
	decodeLocalJSON(t, body, &item)
	if item.Status != "pending" || item.ClientID == "" {
		t.Fatalf("unexpected pending request: %s", body)
	}
	return item
}

func localAPIRequest(client *http.Client, method, url string, payload any) (int, []byte) {
	status, body, err := localAPIRequestWithError(client, method, url, payload)
	if err != nil {
		return 0, []byte(err.Error())
	}
	return status, body
}

func localAPIRequestWithError(client *http.Client, method, url string, payload any) (int, []byte, error) {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return 0, nil, err
	}
	if payload != nil {
		req.Header.Set(echoHeaderContentType, "application/json")
	}
	response, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	contents, err := io.ReadAll(response.Body)
	return response.StatusCode, contents, err
}

const echoHeaderContentType = "Content-Type"

func assertLocalStatus(t *testing.T, actual int, body []byte, expected int) {
	t.Helper()
	if actual != expected {
		t.Fatalf("HTTP status = %d, want %d: %s", actual, expected, body)
	}
}

func assertRaceStatuses(t *testing.T, results []localResult, success, conflict int) {
	t.Helper()
	if len(results) != 2 {
		t.Fatalf("race returned %d results", len(results))
	}
	counts := map[int]int{}
	for _, item := range results {
		counts[item.status]++
	}
	if counts[success] != 1 || counts[conflict] != 1 {
		t.Fatalf("race statuses = %#v, want one %d and one %d; bodies=%s/%s", counts, success, conflict, results[0].body, results[1].body)
	}
}

func localFixtureSlotsURL(baseURL string, fixture *localFixture) string {
	return fmt.Sprintf(
		"%s/api/v1/auto-service-points/%s/slots?from=%s&to=%s",
		baseURL, fixture.pointID,
		fixture.slotStarts[0].Format(time.RFC3339),
		fixture.slotStarts[0].Add(3*time.Hour).Format(time.RFC3339),
	)
}

func decodeLocalJSON(t *testing.T, body []byte, destination any) {
	t.Helper()
	if err := json.Unmarshal(body, destination); err != nil {
		t.Fatalf("decode response %s: %v", body, err)
	}
}
