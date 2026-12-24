package bookings_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/bookings"
)

const localBookingIntegrationSecret = "local-booking-test-secret-at-least-32-bytes"

// actor is a signed-in user; its client sends the access token.
type actor struct {
	id    string
	phone string
	http  *http.Client
}

type bearerTransport string

func (token bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+string(token))
	return http.DefaultTransport.RoundTrip(req)
}

func newActor(t *testing.T, pool *pgxpool.Pool, fixture *localFixture) actor {
	t.Helper()
	ctx := context.Background()
	user := actor{phone: fixture.phone(t)}
	if err := pool.QueryRow(ctx, `INSERT INTO users (phone) VALUES ($1) RETURNING id::text`, user.phone).Scan(&user.id); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1::uuid, 'client') ON CONFLICT DO NOTHING`, user.id); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256([]byte(user.id))
	var sessionID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + interval '1 hour') RETURNING id::text
	`, user.id, hash[:]).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	token, err := auth.NewTokenManager(localBookingIntegrationSecret).Issue(user.id, sessionID, []string{"client"})
	if err != nil {
		t.Fatal(err)
	}
	user.http = &http.Client{Transport: bearerTransport(token)}
	return user
}

func newMember(t *testing.T, pool *pgxpool.Pool, fixture *localFixture, role, status string) actor {
	t.Helper()
	user := newActor(t, pool, fixture)
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role, status)
		VALUES ($1::uuid, $2::uuid, $3, $4)
	`, fixture.pointID, user.id, role, status); err != nil {
		t.Fatal(err)
	}
	return user
}

func newVehicle(t *testing.T, pool *pgxpool.Pool, owner actor) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO garage_vehicles (user_id, make, model, license_plate)
		VALUES ($1::uuid, 'Volkswagen', 'Passat', 'WA12345') RETURNING id::text
	`, owner.id).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func createBookingAs(t *testing.T, user actor, baseURL string, fixture *localFixture, startsAt time.Time, serviceID string) bookings.Booking {
	t.Helper()
	status, body := localAPIRequest(user.http, http.MethodPost, baseURL+"/api/v1/bookings", map[string]any{
		"auto_service_point_id": fixture.pointID, "starts_at": startsAt, "service_id": serviceID, "customer_name": "Клиент", "customer_phone": user.phone,
	})
	assertLocalStatus(t, status, body, http.StatusCreated)
	var item bookings.Booking
	decodeLocalJSON(t, body, &item)
	return item
}

type listOf[T any] struct {
	Items []T `json:"items"`
}

func TestBookingAccessRules(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	other := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)

	driver := newActor(t, pool, fixture)
	booking := createBookingAs(t, driver, server.URL, fixture, fixture.slotStarts[0], fixture.serviceID)
	request := createLocalRequest(t, driver.http, server.URL, fixture, fixture.slotStarts[1], fixture.slotStarts[1].Add(time.Hour))

	my := server.URL + "/api/v1/my"
	point := server.URL + "/api/v1/service/points/" + fixture.pointID
	// Access must be refused although the body is valid, so the bodies carry a real version.
	type call struct {
		method, url string
		payload     any
	}
	start, end := fixture.slotStarts[2], fixture.slotStarts[2].Add(time.Hour)
	clientCalls := []call{
		{http.MethodGet, my + "/bookings/" + booking.ID + "/slots", nil},
		{http.MethodGet, my + "/bookings/" + booking.ID + "/history", nil},
		{http.MethodGet, my + "/booking-requests/" + request.ID + "/history", nil},
		{http.MethodPost, my + "/bookings/" + booking.ID + "/cancel", map[string]any{"version": 1}},
		{http.MethodPost, my + "/bookings/" + booking.ID + "/move", map[string]any{"version": 1, "starts_at": fixture.slotStarts[2]}},
		{http.MethodPost, my + "/booking-requests/" + request.ID + "/accept", map[string]any{"version": 1}},
		{http.MethodPost, my + "/booking-requests/" + request.ID + "/cancel", map[string]any{"version": 1}},
		{http.MethodPost, my + "/booking-requests/" + request.ID + "/move", map[string]any{"version": 1, "desired_starts_at": start, "desired_ends_at": end}},
	}
	pointCalls := []call{
		{http.MethodGet, point + "/bookings", nil},
		{http.MethodGet, point + "/booking-requests", nil},
		{http.MethodGet, point + "/booking-schedule", nil},
		{http.MethodDelete, point + "/booking-schedule", nil},
		{http.MethodGet, point + "/bookings/" + booking.ID + "/history", nil},
		{http.MethodGet, point + "/booking-requests/" + request.ID + "/history", nil},
		{http.MethodPost, point + "/bookings/" + booking.ID + "/cancel", map[string]any{"version": 1, "reason": "Чужая"}},
		{http.MethodPost, point + "/booking-requests/" + request.ID + "/confirm", map[string]any{"version": 1}},
		{http.MethodPost, point + "/booking-requests/" + request.ID + "/reject", map[string]any{"version": 1}},
		{http.MethodPost, point + "/booking-requests/" + request.ID + "/cancel", map[string]any{"version": 1}},
		{http.MethodPost, point + "/booking-requests/" + request.ID + "/propose-time", map[string]any{"version": 1, "starts_at": start, "ends_at": end}},
	}
	refuse := func(name string, client *http.Client, calls []call, want int) {
		t.Helper()
		for _, item := range calls {
			status, body := localAPIRequest(client, item.method, item.url, item.payload)
			if status != want {
				t.Errorf("%s: %s %s = %d, want %d: %s", name, item.method, item.url, status, want, body)
			}
		}
	}

	guest := server.Client()
	refuse("guest", guest, append(append([]call{
		{http.MethodGet, my + "/bookings", nil},
		{http.MethodGet, my + "/booking-requests", nil},
		{http.MethodPost, server.URL + "/api/v1/bookings", map[string]any{}},
		{http.MethodPost, server.URL + "/api/v1/booking-requests", map[string]any{}},
		{http.MethodPut, point + "/booking-schedule", map[string]any{}},
	}, clientCalls...), pointCalls...), http.StatusUnauthorized)

	strangers := map[string]actor{
		"stranger":             newActor(t, pool, fixture),
		"owner of other point": newMember(t, pool, other, "owner", "active"),
		"suspended owner":      newMember(t, pool, fixture, "owner", "suspended"),
	}
	for name, user := range strangers {
		refuse(name, user.http, append(append([]call{}, clientCalls...), pointCalls...), http.StatusNotFound)
	}
	staff := newMember(t, pool, fixture, "staff", "active")
	refuse("staff on the client side", staff.http, clientCalls, http.StatusNotFound)
	refuse("client on the service side", driver.http, pointCalls, http.StatusNotFound)

	// An owner cannot reach a foreign booking through the address of their own point.
	otherOwner := strangers["owner of other point"]
	otherPoint := server.URL + "/api/v1/service/points/" + other.pointID
	refuse("own point, foreign record", otherOwner.http, []call{
		{http.MethodPost, otherPoint + "/bookings/" + booking.ID + "/cancel", map[string]any{"version": 1, "reason": "Чужая"}},
		{http.MethodPost, otherPoint + "/booking-requests/" + request.ID + "/confirm", map[string]any{"version": 1}},
		{http.MethodPost, otherPoint + "/booking-requests/" + request.ID + "/reject", map[string]any{"version": 1}},
		{http.MethodGet, otherPoint + "/bookings/" + booking.ID + "/history", nil},
	}, http.StatusNotFound)

	// The endpoints that used to be open are gone.
	refuse("removed endpoints", staff.http, []call{
		{http.MethodGet, server.URL + "/api/v1/local/bookings", nil},
		{http.MethodGet, server.URL + "/api/v1/local/booking-requests", nil},
		{http.MethodGet, server.URL + "/api/v1/local/service-points/" + fixture.pointID + "/booking-schedule", nil},
		{http.MethodPost, server.URL + "/api/v1/bookings/" + booking.ID + "/cancel", map[string]any{"reason": "x"}},
		{http.MethodPost, server.URL + "/api/v1/booking-requests/" + request.ID + "/confirm", map[string]any{}},
	}, http.StatusNotFound)

	// Nothing above changed the records.
	var bookingVersion, requestVersion int
	if err := pool.QueryRow(context.Background(), `
		SELECT (SELECT version FROM bookings WHERE id = $1::uuid), (SELECT version FROM booking_requests WHERE id = $2::uuid)
	`, booking.ID, request.ID).Scan(&bookingVersion, &requestVersion); err != nil || bookingVersion != 1 || requestVersion != 1 {
		t.Fatalf("refused calls changed records: %d, %d, %v", bookingVersion, requestVersion, err)
	}

	// Slots stay public.
	status, body := localAPIRequest(guest, http.MethodGet, localFixtureSlotsURL(server.URL, fixture), nil)
	assertLocalStatus(t, status, body, http.StatusOK)

	// Everyone on the team sees and handles bookings, but staff cannot change the hours.
	for _, role := range []string{"owner", "manager", "staff"} {
		user := staff
		if role != "staff" {
			user = newMember(t, pool, fixture, role, "active")
		}
		status, body := localAPIRequest(user.http, http.MethodGet, point+"/bookings", nil)
		assertLocalStatus(t, status, body, http.StatusOK)
		var list listOf[bookings.Booking]
		decodeLocalJSON(t, body, &list)
		if len(list.Items) != 1 || list.Items[0].ID != booking.ID {
			t.Fatalf("%s sees %s", role, body)
		}

		status, body = localAPIRequest(user.http, http.MethodGet, point+"/booking-schedule", nil)
		assertLocalStatus(t, status, body, http.StatusOK)
		var schedule bookings.LocalBookingSchedule
		decodeLocalJSON(t, body, &schedule)
		status, body = localAPIRequest(user.http, http.MethodPut, point+"/booking-schedule", map[string]any{
			"booking_resource_id": schedule.BookingResourceID, "time_zone": schedule.TimeZone,
			"slot_duration_minutes": schedule.SlotDurationMinutes, "rules": schedule.Rules,
		})
		want := http.StatusOK
		if role == "staff" {
			want = http.StatusForbidden
		}
		assertLocalStatus(t, status, body, want)
	}
	refuse("staff closes the hours", staff.http, []call{{http.MethodDelete, point + "/booking-schedule", nil}}, http.StatusForbidden)
	status, body = localAPIRequest(staff.http, http.MethodPost, point+"/booking-requests/"+request.ID+"/confirm", map[string]any{"version": 1})
	assertLocalStatus(t, status, body, http.StatusOK)
}

func TestBookingBelongsToSessionNotToTypedPhone(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	victim := newActor(t, pool, fixture)
	author := newActor(t, pool, fixture)

	payload := map[string]any{
		"auto_service_point_id": fixture.pointID, "starts_at": fixture.slotStarts[0], "service_id": fixture.serviceID,
		"customer_name": "Чужое Имя", "customer_phone": victim.phone,
	}
	status, body := localAPIRequest(author.http, http.MethodPost, server.URL+"/api/v1/bookings", payload)
	assertLocalStatus(t, status, body, http.StatusCreated)
	var booking bookings.Booking
	decodeLocalJSON(t, body, &booking)
	if booking.ClientID != author.id || booking.CustomerPhone != victim.phone {
		t.Fatalf("booking must belong to the signed-in user: %s", body)
	}
	for user, want := range map[*actor]int{&victim: 0, &author: 1} {
		status, body := localAPIRequest(user.http, http.MethodGet, server.URL+"/api/v1/my/bookings?client_id="+author.id, nil)
		assertLocalStatus(t, status, body, http.StatusOK)
		var list listOf[bookings.Booking]
		decodeLocalJSON(t, body, &list)
		if len(list.Items) != want {
			t.Fatalf("list has %d items, want %d", len(list.Items), want)
		}
	}
	var name string
	if err := pool.QueryRow(context.Background(), `SELECT display_name FROM users WHERE id = $1::uuid`, victim.id).Scan(&name); err != nil || name != "" {
		t.Fatalf("the owner of the typed phone was renamed to %q, %v", name, err)
	}

	payload["client_id"] = victim.id
	status, body = localAPIRequest(author.http, http.MethodPost, server.URL+"/api/v1/bookings", payload)
	assertLocalStatus(t, status, body, http.StatusBadRequest)
}

func TestBookingVehicleLink(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	driver := newActor(t, pool, fixture)
	stranger := newActor(t, pool, fixture)
	vehicleID, foreignID := newVehicle(t, pool, driver), newVehicle(t, pool, stranger)

	bookingPayload := func(vehicle any) map[string]any {
		return map[string]any{
			"auto_service_point_id": fixture.pointID, "starts_at": fixture.slotStarts[0], "service_id": fixture.serviceID,
			"customer_name": "Клиент", "customer_phone": driver.phone,
			"garage_vehicle_id": vehicle, "vehicle_description": "Passat жены", "vehicle_plate": " WB 777 ",
		}
	}
	requestPayload := func(vehicle any) map[string]any {
		payload := bookingPayload(vehicle)
		delete(payload, "starts_at")
		payload["auto_service_point_id"] = fixture.pointID
		payload["desired_starts_at"], payload["desired_ends_at"] = fixture.slotStarts[1], fixture.slotStarts[1].Add(time.Hour)
		return payload
	}

	status, body := localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", bookingPayload(foreignID))
	assertLocalStatus(t, status, body, http.StatusBadRequest)
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/booking-requests", requestPayload(foreignID))
	assertLocalStatus(t, status, body, http.StatusBadRequest)

	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", bookingPayload(vehicleID))
	assertLocalStatus(t, status, body, http.StatusCreated)
	var booking bookings.Booking
	decodeLocalJSON(t, body, &booking)
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/booking-requests", requestPayload(vehicleID))
	assertLocalStatus(t, status, body, http.StatusCreated)
	var request bookings.BookingRequest
	decodeLocalJSON(t, body, &request)
	if booking.GarageVehicleID == nil || *booking.GarageVehicleID != vehicleID || booking.VehiclePlate != "WB 777" ||
		booking.VehicleDescription != "Passat жены" || request.GarageVehicleID == nil || request.VehiclePlate != "WB 777" {
		t.Fatalf("vehicle is not returned: %+v %+v", booking, request)
	}

	ctx := context.Background()
	// The database refuses a foreign vehicle even without the check in the code.
	if _, err := pool.Exec(ctx, `UPDATE bookings SET garage_vehicle_id = $2::uuid WHERE id = $1::uuid`, booking.ID, foreignID); err == nil {
		t.Fatal("database accepted a vehicle of another client")
	}
	// A car removed from the garage cannot be booked again.
	if _, err := pool.Exec(ctx, `UPDATE garage_vehicles SET deleted_at = now() WHERE id = $1::uuid`, vehicleID); err != nil {
		t.Fatal(err)
	}
	removed := bookingPayload(vehicleID)
	removed["starts_at"] = fixture.slotStarts[2]
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", removed)
	assertLocalStatus(t, status, body, http.StatusBadRequest)
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/booking-requests", requestPayload(vehicleID))
	assertLocalStatus(t, status, body, http.StatusBadRequest)

	// Its final deletion keeps the past bookings with their own copy of the plate.
	if _, err := pool.Exec(ctx, `DELETE FROM garage_vehicles WHERE id = $1::uuid`, vehicleID); err != nil {
		t.Fatalf("delete a booked vehicle: %v", err)
	}
	for _, path := range []string{"/bookings", "/booking-requests"} {
		status, body = localAPIRequest(driver.http, http.MethodGet, server.URL+"/api/v1/my"+path, nil)
		assertLocalStatus(t, status, body, http.StatusOK)
		var list listOf[struct {
			ClientID        string  `json:"client_id"`
			GarageVehicleID *string `json:"garage_vehicle_id"`
			VehiclePlate    string  `json:"vehicle_plate"`
		}]
		decodeLocalJSON(t, body, &list)
		if len(list.Items) != 1 || list.Items[0].GarageVehicleID != nil || list.Items[0].VehiclePlate != "WB 777" || list.Items[0].ClientID != driver.id {
			t.Fatalf("%s after vehicle deletion: %s", path, body)
		}
	}
}

func TestLongServiceOccupiesItsRealLength(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	driver := newActor(t, pool, fixture)
	var longServiceID string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO services (auto_service_point_id, name, duration_minutes)
		VALUES ($1::uuid, 'Замена сцепления', 90) RETURNING id::text
	`, fixture.pointID).Scan(&longServiceID); err != nil {
		t.Fatal(err)
	}
	offered := func(serviceID string) []bookings.Slot {
		t.Helper()
		status, body := localAPIRequest(server.Client(), http.MethodGet, localFixtureSlotsURL(server.URL, fixture)+"&service_id="+serviceID, nil)
		assertLocalStatus(t, status, body, http.StatusOK)
		var response bookings.SlotsResponse
		decodeLocalJSON(t, body, &response)
		return response.Items
	}

	// 90 minutes fit twice into the three open hours.
	slots := offered(longServiceID)
	if len(slots) != 2 || !slots[0].StartsAt.Equal(fixture.slotStarts[0]) || !slots[0].EndsAt.Equal(fixture.slotStarts[0].Add(90*time.Minute)) {
		t.Fatalf("unexpected start times: %+v", slots)
	}
	payload := map[string]any{
		"auto_service_point_id": fixture.pointID, "starts_at": fixture.slotStarts[2], "service_id": longServiceID, "customer_name": "Клиент", "customer_phone": driver.phone,
	}
	status, body := localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", payload)
	assertLocalStatus(t, status, body, http.StatusConflict)

	booking := createBookingAs(t, driver, server.URL, fixture, fixture.slotStarts[0], longServiceID)
	if !booking.EndsAt.Equal(booking.StartsAt.Add(90 * time.Minute)) {
		t.Fatalf("booking lasts %s", booking.EndsAt.Sub(booking.StartsAt))
	}
	// The second hour is half busy, so a one-hour job fits only into the third.
	if slots := offered(fixture.serviceID); len(slots) != 1 || !slots[0].StartsAt.Equal(fixture.slotStarts[2]) {
		t.Fatalf("start times next to a long booking: %+v", slots)
	}
	payload["starts_at"], payload["service_id"] = fixture.slotStarts[1], fixture.serviceID
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", payload)
	assertLocalStatus(t, status, body, http.StatusConflict)

	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/booking-requests", map[string]any{
		"auto_service_point_id": fixture.pointID, "service_id": longServiceID,
		"desired_starts_at": fixture.slotStarts[0], "desired_ends_at": fixture.slotStarts[0].Add(time.Hour),
		"customer_name": "Клиент", "customer_phone": driver.phone,
	})
	assertLocalStatus(t, status, body, http.StatusBadRequest)

	// The booking may overlap its own present time when it moves.
	status, body = localAPIRequest(driver.http, http.MethodGet, fmt.Sprintf(
		"%s/api/v1/my/bookings/%s/slots?from=%s", server.URL, booking.ID, fixture.slotStarts[0].Format(time.RFC3339)), nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var response bookings.SlotsResponse
	decodeLocalJSON(t, body, &response)
	if len(response.Items) < 2 || !response.Items[0].StartsAt.Equal(fixture.slotStarts[0]) || !response.Items[1].StartsAt.Equal(fixture.slotStarts[1]) {
		t.Fatalf("unexpected move times: %s", body)
	}
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/my/bookings/"+booking.ID+"/move",
		map[string]any{"version": booking.Version, "starts_at": fixture.slotStarts[1]})
	assertLocalStatus(t, status, body, http.StatusOK)
	decodeLocalJSON(t, body, &booking)
	if !booking.StartsAt.Equal(fixture.slotStarts[1]) || !booking.EndsAt.Equal(fixture.slotStarts[1].Add(90*time.Minute)) {
		t.Fatalf("unexpected moved booking: %s", body)
	}
	if slots := offered(fixture.serviceID); len(slots) != 1 || !slots[0].StartsAt.Equal(fixture.slotStarts[0]) {
		t.Fatalf("old time was not released: %+v", slots)
	}
}

func TestDriverMovesAndCancelsBooking(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	driver := newActor(t, pool, fixture)
	neighbour := newActor(t, pool, fixture)
	booking := createBookingAs(t, driver, server.URL, fixture, fixture.slotStarts[0], fixture.serviceID)
	createBookingAs(t, neighbour, server.URL, fixture, fixture.slotStarts[1], fixture.serviceID)
	bookingURL := server.URL + "/api/v1/my/bookings/" + booking.ID
	move := func(startsAt time.Time, version, want int) []byte {
		t.Helper()
		status, body := localAPIRequest(driver.http, http.MethodPost, bookingURL+"/move", map[string]any{"version": version, "starts_at": startsAt})
		assertLocalStatus(t, status, body, want)
		return body
	}

	move(fixture.slotStarts[1], 1, http.StatusConflict)                     // taken
	move(fixture.slotStarts[2].Add(20*time.Minute), 1, http.StatusNotFound) // not in the timetable
	move(fixture.slotStarts[2], 7, http.StatusConflict)                     // outdated page
	move(fixture.slotStarts[2], 0, http.StatusBadRequest)
	decodeLocalJSON(t, move(fixture.slotStarts[2], 1, http.StatusOK), &booking)
	if !booking.StartsAt.Equal(fixture.slotStarts[2]) || booking.Version != 2 {
		t.Fatalf("unexpected moved booking: %+v", booking)
	}
	move(fixture.slotStarts[0], 1, http.StatusConflict) // the first page is outdated now

	status, body := localAPIRequest(driver.http, http.MethodPost, bookingURL+"/cancel", map[string]any{"version": 2})
	assertLocalStatus(t, status, body, http.StatusOK)
	move(fixture.slotStarts[0], 3, http.StatusConflict) // cancelled

	started := createBookingAs(t, driver, server.URL, fixture, fixture.slotStarts[0], fixture.serviceID)
	if _, err := pool.Exec(context.Background(), `
		UPDATE bookings SET time_range = tstzrange(now() - interval '10 minutes', now() + interval '50 minutes', '[)') WHERE id = $1::uuid
	`, started.ID); err != nil {
		t.Fatal(err)
	}
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/my/bookings/"+started.ID+"/cancel", map[string]any{"version": 1})
	assertLocalStatus(t, status, body, http.StatusConflict)
}

func TestDriverAnswersProposedTime(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	driver := newActor(t, pool, fixture)
	staff := newMember(t, pool, fixture, "staff", "active")
	hour := func(index int) (time.Time, time.Time) {
		return fixture.slotStarts[index], fixture.slotStarts[index].Add(time.Hour)
	}
	from, to := hour(0)
	request := createLocalRequest(t, driver.http, server.URL, fixture, from, to)
	send := func(user actor, side, action string, payload map[string]any, want int) {
		t.Helper()
		url := fmt.Sprintf("%s/api/v1/%s/booking-requests/%s/%s", server.URL, side, request.ID, action)
		if payload["version"] == nil {
			payload["version"] = request.Version
		}
		status, body := localAPIRequest(user.http, http.MethodPost, url, payload)
		assertLocalStatus(t, status, body, want)
		if want == http.StatusOK {
			decodeLocalJSON(t, body, &request)
		}
	}
	service := "service/points/" + fixture.pointID

	send(driver, "my", "accept", map[string]any{}, http.StatusConflict) // nothing proposed
	from, to = hour(1)
	send(staff, service, "propose-time", map[string]any{"starts_at": from, "ends_at": to}, http.StatusOK)
	send(driver, "my", "accept", map[string]any{"version": 1}, http.StatusConflict)

	// Somebody takes the proposed hour: the database refuses the acceptance.
	neighbour := createBookingAs(t, newActor(t, pool, fixture), server.URL, fixture, fixture.slotStarts[1], fixture.serviceID)
	send(driver, "my", "accept", map[string]any{}, http.StatusConflict)
	status, body := localAPIRequest(staff.http, http.MethodPost, server.URL+"/api/v1/"+service+"/bookings/"+neighbour.ID+"/cancel",
		map[string]any{"version": 1, "reason": "Освободили"})
	assertLocalStatus(t, status, body, http.StatusOK)

	send(driver, "my", "accept", map[string]any{}, http.StatusOK)
	if request.Status != "confirmed" || !request.AgreedStartsAt.Equal(from) || request.BookingResourceID != fixture.resourceID {
		t.Fatalf("unexpected accepted request: %+v", request)
	}

	// Another time goes back to the service and releases the agreed hour.
	from, to = hour(2)
	send(driver, "my", "move", map[string]any{"desired_starts_at": from, "desired_ends_at": from.Add(30 * time.Minute)}, http.StatusBadRequest)
	send(driver, "my", "move", map[string]any{"desired_starts_at": from, "desired_ends_at": to}, http.StatusOK)
	if request.Status != "pending" || request.AgreedStartsAt != nil || request.ProposedStartsAt != nil || !request.DesiredStartsAt.Equal(from) {
		t.Fatalf("unexpected moved request: %+v", request)
	}
	createBookingAs(t, driver, server.URL, fixture, fixture.slotStarts[1], fixture.serviceID)

	send(driver, "my", "cancel", map[string]any{}, http.StatusOK)
	send(driver, "my", "cancel", map[string]any{}, http.StatusConflict)
}
