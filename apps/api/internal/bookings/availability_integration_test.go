package bookings_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/bookings"
)

// newPlainPoint is a service as its owner creates it: no offers, resources or
// booking hours. The fixture cleans it up together with its bookings.
func newPlainPoint(t *testing.T, pool *pgxpool.Pool) *localFixture {
	t.Helper()
	fixture := newLocalFixture(t, pool)
	for _, table := range []string{"booking_resources", "services"} {
		if _, err := pool.Exec(context.Background(), `DELETE FROM `+table+` WHERE auto_service_point_id = $1::uuid`, fixture.pointID); err != nil {
			t.Fatal(err)
		}
	}
	return fixture
}

// databaseState is a checksum of the content of every table.
func databaseState(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	ctx := context.Background()
	rows, err := pool.Query(ctx, `SELECT tablename::text FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'spatial_ref_sys'`)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	state := make(map[string]string, len(tables))
	for _, table := range tables {
		var sum string
		if err := pool.QueryRow(ctx, `SELECT count(*) || ':' || COALESCE(md5(string_agg(row::text, '|' ORDER BY row::text)), '') FROM `+
			pgx.Identifier{table}.Sanitize()+` AS row`).Scan(&sum); err != nil {
			t.Fatal(err)
		}
		state[table] = sum
	}
	return state
}

// assertIntervals compares the occupied time with the confirmed records.
func assertIntervals(t *testing.T, pool *pgxpool.Pool, pointID string, want int) {
	t.Helper()
	var occupied, different int
	if err := pool.QueryRow(context.Background(), `
		WITH expected AS (
			SELECT booking_resource_id, id AS booking_id, NULL::uuid AS booking_request_id, time_range
			FROM bookings WHERE auto_service_point_id = $1::uuid AND status = 'confirmed'
			UNION ALL
			SELECT booking_resource_id, NULL, id, agreed_time_range
			FROM booking_requests WHERE auto_service_point_id = $1::uuid AND status = 'confirmed'
		), actual AS (
			SELECT i.booking_resource_id, i.booking_id, i.booking_request_id, i.time_range
			FROM booking_resource_intervals i
			JOIN booking_resources r ON r.id = i.booking_resource_id
			WHERE r.auto_service_point_id = $1::uuid
		)
		SELECT (SELECT count(*) FROM actual), (
			SELECT count(*) FROM (
				(SELECT * FROM expected EXCEPT ALL SELECT * FROM actual)
				UNION ALL
				(SELECT * FROM actual EXCEPT ALL SELECT * FROM expected)
			) difference
		)
	`, pointID).Scan(&occupied, &different); err != nil {
		t.Fatal(err)
	}
	if occupied != want || different != 0 {
		t.Fatalf("occupied intervals = %d, want %d; %d differ from the confirmed records", occupied, want, different)
	}
}

func TestPublicReadsWriteNothing(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	plain, configured := newPlainPoint(t, pool), newLocalFixture(t, pool)
	owner := newMember(t, pool, plain, "owner", "active")

	before := databaseState(t, pool)
	for range 3 {
		for _, path := range []string{
			"/" + plain.pointID + "/slots?limit=200",
			"/" + configured.pointID + "/slots?service_id=" + configured.serviceID,
			"/nearest-slots?ids=" + plain.pointID + "," + configured.pointID,
			"/" + plain.pointID,
			"?q=" + "ТО",
		} {
			status, body := localAPIRequest(server.Client(), http.MethodGet, server.URL+"/api/v1/auto-service-points"+path, nil)
			assertLocalStatus(t, status, body, http.StatusOK)
			if strings.Contains(string(body), "Обслуживание автомобиля") && strings.Contains(path, plain.pointID) {
				t.Fatalf("an offer appeared by itself: %s", body)
			}
		}
		status, body := localAPIRequest(owner.http, http.MethodGet, server.URL+"/api/v1/service/points/"+plain.pointID+"/booking-schedule", nil)
		assertLocalStatus(t, status, body, http.StatusOK)
	}
	for table, sum := range databaseState(t, pool) {
		// Analytics of the search is written on purpose and is not booking data.
		if before[table] != sum && table != "analytics_events" {
			t.Errorf("reads changed table %s: %s, was %s", table, sum, before[table])
		}
	}
}

func TestBookingWithoutOffer(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	fixture := newPlainPoint(t, pool)
	driver := newActor(t, pool, fixture)
	saveHours(t, newMember(t, pool, fixture, "owner", "active"), server.URL, fixture.pointID, "Europe/Warsaw", workWeek("09:00", "18:00"))

	status, body := localAPIRequest(server.Client(), http.MethodGet, server.URL+"/api/v1/auto-service-points/"+fixture.pointID+"/slots", nil)
	assertLocalStatus(t, status, body, http.StatusOK)
	var slots bookings.SlotsResponse
	decodeLocalJSON(t, body, &slots)
	if len(slots.Items) < 2 || len(slots.Services) != 0 || slots.SlotDurationMinutes != 60 {
		t.Fatalf("a service without offers must still offer time: %s", body)
	}

	payload := map[string]any{
		"auto_service_point_id": fixture.pointID, "service_id": "", "starts_at": slots.Items[0].StartsAt,
		"customer_name": "Клиент", "customer_phone": driver.phone,
	}
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", payload)
	assertLocalStatus(t, status, body, http.StatusBadRequest) // the work is not described
	payload["comment"] = "Скрипит дверь"
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/bookings", payload)
	assertLocalStatus(t, status, body, http.StatusCreated)
	var booking bookings.Booking
	decodeLocalJSON(t, body, &booking)
	if booking.ServiceID != "" || booking.ServiceName != "" || booking.BookingResourceID == "" || booking.EndsAt.Sub(booking.StartsAt) != time.Hour {
		t.Fatalf("unexpected booking: %s", body)
	}

	delete(payload, "starts_at")
	payload["desired_starts_at"], payload["desired_ends_at"] = slots.Items[1].StartsAt, slots.Items[1].EndsAt
	status, body = localAPIRequest(driver.http, http.MethodPost, server.URL+"/api/v1/booking-requests", payload)
	assertLocalStatus(t, status, body, http.StatusCreated)

	var offers, resources int
	if err := pool.QueryRow(context.Background(), `
		SELECT (SELECT count(*) FROM services WHERE auto_service_point_id = $1::uuid),
			(SELECT count(*) FROM booking_resources WHERE auto_service_point_id = $1::uuid)
	`, fixture.pointID).Scan(&offers, &resources); err != nil || offers != 0 || resources != 1 {
		t.Fatalf("offers = %d, resources = %d, %v", offers, resources, err)
	}
	assertIntervals(t, pool, fixture.pointID, 1)
}

func TestNearestSlots(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	fixture, plain, requestsOnly := newLocalFixture(t, pool), newPlainPoint(t, pool), newLocalFixture(t, pool)
	if _, err := pool.Exec(context.Background(), `UPDATE auto_service_points SET booking_mode = 'request' WHERE id = $1::uuid`, requestsOnly.pointID); err != nil {
		t.Fatal(err)
	}
	saveHours(t, newMember(t, pool, plain, "owner", "active"), server.URL, plain.pointID, "UTC", workWeek("09:00", "18:00"))
	createBookingAs(t, newActor(t, pool, fixture), server.URL, fixture, fixture.slotStarts[0], fixture.serviceID)

	nearest := func(query string, want int) []bookings.NearestSlot {
		t.Helper()
		status, body := localAPIRequest(server.Client(), http.MethodGet, server.URL+"/api/v1/auto-service-points/nearest-slots?"+query, nil)
		assertLocalStatus(t, status, body, want)
		var list listOf[bookings.NearestSlot]
		if want == http.StatusOK {
			decodeLocalJSON(t, body, &list)
		}
		return list.Items
	}
	const missing = "00000000-0000-0000-0000-000000000001"
	ids := "ids=" + strings.Join([]string{requestsOnly.pointID, fixture.pointID, missing, plain.pointID, strings.ToUpper(fixture.pointID)}, ",")
	items := nearest(ids, http.StatusOK)
	if len(items) != 2 || items[0].AutoServicePointID != fixture.pointID || !items[0].StartsAt.Equal(fixture.slotStarts[1]) ||
		items[0].TimeZone != "UTC" || items[1].AutoServicePointID != plain.pointID {
		t.Fatalf("unexpected nearest times: %+v", items)
	}
	// Two hours are left before closing, so three hours do not fit.
	if items := nearest(ids+"&duration_minutes=120", http.StatusOK); !items[0].StartsAt.Equal(fixture.slotStarts[1]) || !items[0].EndsAt.Equal(fixture.slotStarts[1].Add(2*time.Hour)) {
		t.Fatalf("unexpected time for a long job: %+v", items)
	}
	if items := nearest("ids="+fixture.pointID+"&duration_minutes=180", http.StatusOK); len(items) != 0 {
		t.Fatalf("a job that does not fit is offered: %+v", items)
	}
	for _, query := range []string{"", "ids=bad", "ids=" + fixture.pointID + "&duration_minutes=0", "ids=" + strings.TrimSuffix(strings.Repeat(missing+",", 51), ",")} {
		nearest(query, http.StatusBadRequest)
	}
}

func TestStartedVisitCannotBeCancelledOrMoved(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	driver, staff := newActor(t, pool, fixture), newMember(t, pool, fixture, "staff", "active")
	point := server.URL + "/api/v1/service/points/" + fixture.pointID
	booking := createBookingAs(t, driver, server.URL, fixture, fixture.slotStarts[0], fixture.serviceID)
	request := createLocalRequest(t, driver.http, server.URL, fixture, fixture.slotStarts[1], fixture.slotStarts[1].Add(time.Hour))
	status, body := localAPIRequest(staff.http, http.MethodPost, point+"/booking-requests/"+request.ID+"/confirm", map[string]any{"version": 1})
	assertLocalStatus(t, status, body, http.StatusOK)
	for table, id := range map[string]string{"bookings SET time_range": booking.ID, "booking_requests SET agreed_time_range": request.ID} {
		if _, err := pool.Exec(context.Background(), `UPDATE `+table+` = tstzrange(now() - interval '1 minute', now() + interval '59 minutes', '[)') WHERE id = $1::uuid`, id); err != nil {
			t.Fatal(err)
		}
	}

	later := fixture.slotStarts[2]
	my := server.URL + "/api/v1/my"
	for _, call := range []struct {
		user    actor
		url     string
		payload map[string]any
	}{
		{driver, my + "/bookings/" + booking.ID + "/cancel", map[string]any{"version": 1}},
		{driver, my + "/bookings/" + booking.ID + "/move", map[string]any{"version": 1, "starts_at": later}},
		{staff, point + "/bookings/" + booking.ID + "/cancel", map[string]any{"version": 1, "reason": "Не приехал"}},
		{driver, my + "/booking-requests/" + request.ID + "/cancel", map[string]any{"version": 2}},
		{driver, my + "/booking-requests/" + request.ID + "/move", map[string]any{"version": 2, "desired_starts_at": later, "desired_ends_at": later.Add(time.Hour)}},
		{staff, point + "/booking-requests/" + request.ID + "/cancel", map[string]any{"version": 2}},
	} {
		status, body := localAPIRequest(call.user.http, http.MethodPost, call.url, call.payload)
		if status != http.StatusConflict || !strings.Contains(string(body), "already started") {
			t.Errorf("%s = %d: %s", call.url, status, body)
		}
	}
	var statuses string
	if err := pool.QueryRow(context.Background(), `
		SELECT (SELECT status FROM bookings WHERE id = $1::uuid) || ' ' || (SELECT status FROM booking_requests WHERE id = $2::uuid)
	`, booking.ID, request.ID).Scan(&statuses); err != nil || statuses != "confirmed confirmed" {
		t.Fatalf("statuses = %s, %v", statuses, err)
	}
}

func TestIntervalsFollowEveryAction(t *testing.T) {
	pool := localBookingTestPool(t)
	fixture := newLocalFixture(t, pool)
	server := newLocalBookingServer(t, pool)
	driver, staff := newActor(t, pool, fixture), newMember(t, pool, fixture, "staff", "active")
	my, point := server.URL+"/api/v1/my", server.URL+"/api/v1/service/points/"+fixture.pointID
	start := fixture.slotStarts
	send := func(user actor, url string, payload map[string]any, occupied int) {
		t.Helper()
		status, body := localAPIRequest(user.http, http.MethodPost, url, payload)
		assertLocalStatus(t, status, body, http.StatusOK)
		assertIntervals(t, pool, fixture.pointID, occupied)
	}

	booking := createBookingAs(t, driver, server.URL, fixture, start[0], fixture.serviceID)
	assertIntervals(t, pool, fixture.pointID, 1)
	send(driver, my+"/bookings/"+booking.ID+"/move", map[string]any{"version": 1, "starts_at": start[1]}, 1)

	request := createLocalRequest(t, driver.http, server.URL, fixture, start[0], start[0].Add(time.Hour))
	assertIntervals(t, pool, fixture.pointID, 1)
	requestURL := "/booking-requests/" + request.ID
	send(staff, point+requestURL+"/confirm", map[string]any{"version": 1}, 2)
	send(driver, my+requestURL+"/move", map[string]any{"version": 2, "desired_starts_at": start[2], "desired_ends_at": start[2].Add(time.Hour)}, 1)
	send(staff, point+requestURL+"/propose-time", map[string]any{"version": 3, "starts_at": start[0], "ends_at": start[0].Add(time.Hour)}, 1)
	send(driver, my+requestURL+"/accept", map[string]any{"version": 4}, 2)
	send(staff, point+requestURL+"/cancel", map[string]any{"version": 5}, 1)
	send(staff, point+"/bookings/"+booking.ID+"/cancel", map[string]any{"version": 2, "reason": "Пост закрыт"}, 0)
}

// Creating, moving and confirming aim at one time together: one of them wins.
func TestConcurrentActionsForOneTime(t *testing.T) {
	pool := localBookingTestPool(t)
	server := newLocalBookingServer(t, pool)
	for round := range 5 {
		fixture := newLocalFixture(t, pool)
		driver, staff := newActor(t, pool, fixture), newMember(t, pool, fixture, "staff", "active")
		target := fixture.slotStarts[2]
		moved := createBookingAs(t, driver, server.URL, fixture, fixture.slotStarts[0], fixture.serviceID)
		movedToo := createBookingAs(t, driver, server.URL, fixture, fixture.slotStarts[1], fixture.serviceID)
		request := createLocalRequest(t, driver.http, server.URL, fixture, target, target.Add(time.Hour))

		create := map[string]any{
			"auto_service_point_id": fixture.pointID, "service_id": fixture.serviceID, "starts_at": target,
			"customer_name": "Клиент", "customer_phone": driver.phone,
		}
		calls := []struct {
			user    actor
			path    string
			payload map[string]any
		}{
			{driver, "/bookings", create},
			{driver, "/bookings", create},
			{driver, "/my/bookings/" + moved.ID + "/move", map[string]any{"version": 1, "starts_at": target}},
			{driver, "/my/bookings/" + movedToo.ID + "/move", map[string]any{"version": 1, "starts_at": target}},
			{staff, fmt.Sprintf("/service/points/%s/booking-requests/%s/confirm", fixture.pointID, request.ID), map[string]any{"version": 1}},
		}
		statuses := make([]int, len(calls))
		var wg sync.WaitGroup
		for index, call := range calls {
			wg.Go(func() {
				statuses[index], _ = localAPIRequest(call.user.http, http.MethodPost, server.URL+"/api/v1"+call.path, call.payload)
			})
		}
		wg.Wait()
		winners := 0
		for _, status := range statuses {
			if status == http.StatusOK || status == http.StatusCreated {
				winners++
			} else if status != http.StatusConflict {
				t.Fatalf("round %d: statuses %v", round, statuses)
			}
		}
		var confirmed int
		if err := pool.QueryRow(context.Background(), `
			SELECT (SELECT count(*) FROM bookings WHERE auto_service_point_id = $1::uuid AND status = 'confirmed')
				+ (SELECT count(*) FROM booking_requests WHERE auto_service_point_id = $1::uuid AND status = 'confirmed')
		`, fixture.pointID).Scan(&confirmed); err != nil {
			t.Fatal(err)
		}
		if winners != 1 {
			t.Fatalf("round %d: %d winners, statuses %v", round, winners, statuses)
		}
		assertIntervals(t, pool, fixture.pointID, confirmed)
	}
}
