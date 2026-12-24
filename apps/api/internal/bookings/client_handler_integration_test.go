package bookings_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/bookings"
)

const localBookingIntegrationSecret = "local-booking-test-secret-at-least-32-bytes"

func TestClientBookingListsAreAuthenticatedAndIsolated(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	client := server.Client()
	ctx := context.Background()

	for _, path := range []string{"/api/v1/my/bookings", "/api/v1/my/booking-requests"} {
		status, body := localClientListRequest(client, server.URL+path, "")
		assertLocalStatus(t, status, body, http.StatusUnauthorized)
	}

	firstPhone := fixture.phone(t)
	secondPhone := fixture.phone(t)
	firstBooking := createClientListBooking(t, client, server.URL, fixture, fixture.slotIDs[0], firstPhone, "Первый Клиент")
	secondBooking := createClientListBooking(t, client, server.URL, fixture, fixture.slotIDs[1], secondPhone, "Второй Клиент")
	if firstBooking.ClientID == secondBooking.ClientID {
		t.Fatal("test clients must be different users")
	}
	firstRequest := createClientListRequest(t, client, server.URL, fixture, firstPhone, "Первый Клиент", fixture.slotStarts[0].Add(24*time.Hour))
	secondRequest := createClientListRequest(t, client, server.URL, fixture, secondPhone, "Второй Клиент", fixture.slotStarts[1].Add(24*time.Hour))

	tokens := auth.NewTokenManager(localBookingIntegrationSecret)
	firstToken := createClientListToken(t, pool, tokens, firstBooking.ClientID)
	secondToken := createClientListToken(t, pool, tokens, secondBooking.ClientID)

	var pointName, timeZone string
	if err := pool.QueryRow(ctx, `SELECT name, time_zone FROM auto_service_points WHERE id = $1::uuid`, fixture.pointID).Scan(&pointName, &timeZone); err != nil {
		t.Fatal(err)
	}
	assertClientBookingList(t, client, server.URL, firstToken, "", firstBooking, pointName, timeZone)
	assertClientBookingList(t, client, server.URL, secondToken, "", secondBooking, pointName, timeZone)
	// A caller-supplied client_id cannot replace the authenticated principal.
	assertClientBookingList(t, client, server.URL, firstToken, "?client_id="+secondBooking.ClientID, firstBooking, pointName, timeZone)
	assertClientRequestList(t, client, server.URL, firstToken, "", firstRequest, pointName, timeZone)
	assertClientRequestList(t, client, server.URL, secondToken, "", secondRequest, pointName, timeZone)
	assertClientRequestList(t, client, server.URL, firstToken, "?client_id="+secondRequest.ClientID, firstRequest, pointName, timeZone)

	// The existing operator list remains public and can still see both clients.
	status, body := localClientListRequest(client, server.URL+"/api/v1/local/bookings?point_id="+fixture.pointID, "")
	assertLocalStatus(t, status, body, http.StatusOK)
	var operatorList struct {
		Items []bookings.Booking `json:"items"`
	}
	decodeLocalJSON(t, body, &operatorList)
	if len(operatorList.Items) != 2 {
		t.Fatalf("public operator list returned %d bookings, want 2: %s", len(operatorList.Items), body)
	}
}

func createClientListBooking(t *testing.T, client *http.Client, baseURL string, fixture *localFixture, slotID, phone, name string) bookings.Booking {
	t.Helper()
	status, body := localAPIRequest(client, http.MethodPost, baseURL+"/api/v1/bookings", map[string]any{
		"slot_id": slotID, "service_id": fixture.serviceID,
		"customer_name": name, "customer_phone": phone,
	})
	assertLocalStatus(t, status, body, http.StatusCreated)
	var item bookings.Booking
	decodeLocalJSON(t, body, &item)
	return item
}

func createClientListRequest(t *testing.T, client *http.Client, baseURL string, fixture *localFixture, phone, name string, startsAt time.Time) bookings.BookingRequest {
	t.Helper()
	status, body := localAPIRequest(client, http.MethodPost, baseURL+"/api/v1/booking-requests", map[string]any{
		"auto_service_point_id": fixture.pointID, "service_id": fixture.serviceID,
		"desired_starts_at": startsAt, "desired_ends_at": startsAt.Add(time.Hour),
		"customer_name": name, "customer_phone": phone,
	})
	assertLocalStatus(t, status, body, http.StatusCreated)
	var item bookings.BookingRequest
	decodeLocalJSON(t, body, &item)
	return item
}

func createClientListToken(t *testing.T, pool *pgxpool.Pool, tokens *auth.TokenManager, userID string) string {
	t.Helper()
	hash := sha256.Sum256([]byte(userID + "client-booking-list-integration"))
	var sessionID string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + interval '1 hour') RETURNING id::text
	`, userID, hash[:]).Scan(&sessionID); err != nil {
		t.Fatalf("create client list session: %v", err)
	}
	token, err := tokens.Issue(userID, sessionID, []string{"client"})
	if err != nil {
		t.Fatalf("issue client list token: %v", err)
	}
	return token
}

func assertClientBookingList(t *testing.T, client *http.Client, baseURL, token, query string, expected bookings.Booking, pointName, timeZone string) {
	t.Helper()
	status, body := localClientListRequest(client, baseURL+"/api/v1/my/bookings"+query, token)
	assertLocalStatus(t, status, body, http.StatusOK)
	var response struct {
		Items []bookings.Booking `json:"items"`
	}
	decodeLocalJSON(t, body, &response)
	if len(response.Items) != 1 {
		t.Fatalf("client booking list returned %d items, want 1: %s", len(response.Items), body)
	}
	item := response.Items[0]
	if item.ID != expected.ID || item.ClientID != expected.ClientID ||
		item.ServiceName != "Тестовое обслуживание" || item.ServicePointName != pointName || item.TimeZone != timeZone {
		t.Fatalf("unexpected client booking list item: %s", body)
	}
}

func assertClientRequestList(t *testing.T, client *http.Client, baseURL, token, query string, expected bookings.BookingRequest, pointName, timeZone string) {
	t.Helper()
	status, body := localClientListRequest(client, baseURL+"/api/v1/my/booking-requests"+query, token)
	assertLocalStatus(t, status, body, http.StatusOK)
	var response struct {
		Items []bookings.BookingRequest `json:"items"`
	}
	decodeLocalJSON(t, body, &response)
	if len(response.Items) != 1 {
		t.Fatalf("client booking request list returned %d items, want 1: %s", len(response.Items), body)
	}
	item := response.Items[0]
	if item.ID != expected.ID || item.ClientID != expected.ClientID ||
		item.ServiceName != "Тестовое обслуживание" || item.ServicePointName != pointName || item.TimeZone != timeZone {
		t.Fatalf("unexpected client booking request list item: %s", body)
	}
}

func localClientListRequest(client *http.Client, url, token string) (int, []byte) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, []byte(err.Error())
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(req)
	if err != nil {
		return 0, []byte(fmt.Sprintf("request failed: %v", err))
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, []byte(fmt.Sprintf("read response: %v", err))
	}
	return response.StatusCode, body
}
