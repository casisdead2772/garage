package connecttest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// patchCard sends the current updated_at together with the given JSON fields.
func (e *env) patchCard(admin person, pointID, fields string, want int) map[string]any {
	e.t.Helper()
	path := "/api/v1/admin/service-points/" + pointID
	current := e.call(admin, "GET", path, "", http.StatusOK)
	return e.call(admin, "PATCH", path, fmt.Sprintf(`{"updated_at":%q,%s}`, current["updated_at"], fields), want)
}

func (e *env) tag(kind, slug string) string {
	e.t.Helper()
	return e.scalar(`SELECT id::text FROM tags WHERE kind = $1 AND slug = $2 AND is_active`, kind, slug)
}

func TestAdminCardIsForAdministratorsOnly(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.person()
	pointID := e.point("Zamknięta karta", e.phone())
	e.claim(owner, pointID)
	base := "/api/v1/admin/service-points/" + pointID
	for _, request := range [][2]string{
		{"GET", base}, {"PATCH", base}, {"POST", base + "/photo"}, {"DELETE", base + "/photo"},
		{"GET", base + "/tags"}, {"PATCH", base + "/tags"},
		{"GET", base + "/phones"}, {"POST", base + "/phones"}, {"DELETE", base + "/phones/" + pointID},
		{"GET", base + "/services"}, {"POST", base + "/services"}, {"PUT", base + "/services/" + pointID},
	} {
		e.call(owner, request[0], request[1], `{}`, http.StatusForbidden)
		e.call(person{}, request[0], request[1], `{}`, http.StatusUnauthorized)
	}
}

func TestAdminEditsEveryField(t *testing.T) {
	e := newEnv(t, nil)
	admin := e.person("admin")
	pointID := e.point("Do edycji", e.phone())
	fields := map[string]any{
		"name": "Nowa nazwa " + e.run, "name_ru": "Новое имя", "category": "tyres", "brand": "Marka",
		"operator_name": "Operator sp. z o.o.", "website": "https://example.com/", "description": "Описание",
		"phone": e.phone(), "price_category": "premium", "booking_mode": "request",
		"verification_status": "verified", "time_zone": "Europe/Lisbon", "address": "ul. Prosta 5, Kraków",
		"street": "Prosta", "housenumber": "5", "postcode": "30-001", "city": "Kraków",
		"latitude": 50.06, "longitude": 19.94,
	}
	body, _ := json.Marshal(fields)
	e.patchCard(admin, pointID, strings.Trim(string(body), "{}"), http.StatusOK)
	saved := e.call(admin, "GET", "/api/v1/admin/service-points/"+pointID, "", http.StatusOK)
	for name, want := range fields {
		if saved[name] != want {
			t.Errorf("%s = %v, want %v", name, saved[name], want)
		}
	}
	// Optional values can be cleared, required ones cannot.
	cleared := e.patchCard(admin, pointID, `"operator_name":"","street":null,"postcode":""`, http.StatusOK)
	if cleared["operator_name"] != nil || cleared["street"] != nil || cleared["postcode"] != nil || cleared["housenumber"] != "5" {
		t.Fatalf("values were not cleared: %v", cleared)
	}
	for _, invalid := range []string{
		`"time_zone":"Mars/Base"`, `"time_zone":""`, `"booking_mode":"sometimes"`, `"verification_status":null`,
		`"latitude":91,"longitude":10`, `"latitude":10,"longitude":-181`, `"latitude":10`,
	} {
		e.patchCard(admin, pointID, invalid, http.StatusBadRequest)
	}
	// Reading slots must not switch the chosen booking mode back.
	e.call(admin, "GET", "/api/v1/auto-service-points/"+pointID+"/slots", "", http.StatusOK)
	if mode := e.scalar(`SELECT booking_mode FROM auto_service_points WHERE id = $1::uuid`, pointID); mode != "request" {
		t.Fatalf("booking mode = %s", mode)
	}
	// An older copy of the card cannot overwrite a newer one.
	e.call(admin, "PATCH", "/api/v1/admin/service-points/"+pointID,
		fmt.Sprintf(`{"updated_at":%q,"name":"Stara"}`, saved["updated_at"]), http.StatusConflict)
}

func TestAdminTagsAppearInCardAndSearch(t *testing.T) {
	e := newEnv(t, nil)
	admin, owner := e.person("admin"), e.person()
	pointID := e.point("Tagowany", e.phone())
	e.claim(owner, pointID)
	path := "/api/v1/admin/service-points/" + pointID + "/tags"
	work, vehicleMake := e.tag("specialization", "general-maintenance"), e.tag("vehicle_make", "bmw")

	e.call(owner, "POST", "/api/v1/service/points/"+pointID+"/tags", fmt.Sprintf(
		`{"tag_id":%q,"evidence":{"url":"https://example.com/bmw","comment":"Работаем с BMW"}}`, vehicleMake), http.StatusCreated)
	changed := items(e.call(admin, "PATCH", path, fmt.Sprintf(`{"add":[%q,%q]}`, work, vehicleMake), http.StatusOK))
	if len(changed) != 2 {
		t.Fatalf("tags = %v", changed)
	}
	for _, item := range changed {
		if item["status"] != "verified" || item["verified_by"] != admin.id {
			t.Fatalf("tag is not verified by the administrator: %v", item)
		}
		requester, evidence := admin.id, item["evidence"].(map[string]any)
		if item["tag"].(map[string]any)["id"] == vehicleMake {
			// The request of the owner is resolved and keeps its author.
			requester = owner.id
			if evidence["comment"] != "Работаем с BMW" {
				t.Fatalf("evidence was replaced: %v", evidence)
			}
		} else if evidence["source"] != "admin" {
			t.Fatalf("evidence does not say who added the tag: %v", evidence)
		}
		if item["requested_by"] != requester {
			t.Fatalf("requested_by = %v, want %s", item["requested_by"], requester)
		}
	}

	inSearch := func(filter string) bool {
		for _, item := range items(e.call(person{}, "GET", "/api/v1/auto-service-points?q=Tagowany+"+e.run+"&"+filter, "", http.StatusOK)) {
			if item["id"] == pointID {
				return true
			}
		}
		return false
	}
	if !inSearch("tag=general-maintenance") || !inSearch("make=bmw") {
		t.Fatal("search does not find the card by its new tags")
	}
	if card := e.call(person{}, "GET", "/api/v1/auto-service-points/"+pointID, "", http.StatusOK); len(card["tags"].([]any)) != 2 {
		t.Fatalf("public card tags = %v", card["tags"])
	}

	left := items(e.call(admin, "PATCH", path, fmt.Sprintf(`{"remove":[%q]}`, vehicleMake), http.StatusOK))
	if len(left) != 1 || inSearch("make=bmw") {
		t.Fatalf("the make was not removed: %v", left)
	}
	e.call(admin, "PATCH", path, `{}`, http.StatusBadRequest)
	e.call(admin, "PATCH", path, fmt.Sprintf(`{"add":[%q],"remove":[%q]}`, work, work), http.StatusBadRequest)
	e.call(admin, "PATCH", path, fmt.Sprintf(`{"add":[%q]}`, pointID), http.StatusNotFound)
}

func TestAdminCoordinatesChangeDistance(t *testing.T) {
	e := newEnv(t, nil)
	admin := e.person("admin")
	pointID := e.point("Dystans", e.phone())
	distance := func() float64 {
		t.Helper()
		found := items(e.call(person{}, "GET", "/api/v1/auto-service-points?q=Dystans+"+e.run+"&lat=51.76&lng=19.45&radius=50000", "", http.StatusOK))
		if len(found) != 1 {
			t.Fatalf("found %d cards", len(found))
		}
		return found[0]["distance_meters"].(float64)
	}
	if before := distance(); before > 1 {
		t.Fatalf("distance before = %f", before)
	}
	e.patchCard(admin, pointID, `"latitude":51.77,"longitude":19.45`, http.StatusOK)
	if after := distance(); after < 1000 || after > 1250 {
		t.Fatalf("distance after = %f, want about 1.1 km", after)
	}
}

func week(opens, closes string) string {
	rules := make([]string, 7)
	for day := range rules {
		rules[day] = fmt.Sprintf(`{"weekday":%d,"is_closed":false,"opens_at":%q,"closes_at":%q}`, day, opens, closes)
	}
	return "[" + strings.Join(rules, ",") + "]"
}

func TestScheduleChangeKeepsBookings(t *testing.T) {
	e := newEnv(t, nil)
	admin, owner, driver := e.person("admin"), e.person(), e.person()
	pointID := e.point("Grafik", e.phone())
	e.claim(owner, pointID)
	e.patchCard(admin, pointID, `"booking_mode":"both","opening_hours_rules":`+week("09:00", "18:00"), http.StatusOK)

	schedulePath := "/api/v1/service/points/" + pointID + "/booking-schedule"
	saveHours := func(zone, opens, closes string) {
		t.Helper()
		e.call(owner, "PUT", schedulePath, fmt.Sprintf(
			`{"booking_resource_id":"","time_zone":%q,"slot_duration_minutes":60,"rules":%s}`, zone, week(opens, closes)), http.StatusOK)
	}

	// starts lists the free local times of the coming days.
	starts := func(zone string) map[string]time.Time {
		t.Helper()
		location, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		free := map[string]time.Time{}
		for _, slot := range items(e.call(driver, "GET", "/api/v1/auto-service-points/"+pointID+"/slots", "", http.StatusOK)) {
			at, err := time.Parse(time.RFC3339, slot["starts_at"].(string))
			if err != nil {
				t.Fatal(err)
			}
			free[at.In(location).Format("15:04")] = at
		}
		return free
	}
	expect := func(zone, open, closed string) {
		t.Helper()
		free := starts(zone)
		if _, ok := free[open]; !ok {
			t.Fatalf("%s must be free in %s: %v", open, zone, free)
		}
		if _, ok := free[closed]; ok {
			t.Fatalf("%s must be closed in %s: %v", closed, zone, free)
		}
	}

	if free := starts("Europe/Warsaw"); len(free) != 0 {
		t.Fatalf("the hours of the card opened booking: %v", free)
	}
	saveHours("Europe/Warsaw", "09:00", "18:00")
	booking := e.call(driver, "POST", "/api/v1/bookings", fmt.Sprintf(
		`{"auto_service_point_id":%q,"starts_at":%q,"customer_name":"Kierowca","customer_phone":%q,"comment":"Stuki"}`,
		pointID, starts("Europe/Warsaw")["09:00"].Format(time.RFC3339), driver.phone), http.StatusCreated)
	const bookingRow = `SELECT concat(status, time_range) FROM bookings WHERE id = $1::uuid`
	before := e.scalar(bookingRow, booking["id"])

	saveHours("Europe/Warsaw", "11:00", "15:00")
	expect("Europe/Warsaw", "11:00", "09:00")
	e.patchCard(admin, pointID, `"time_zone":"Europe/London"`, http.StatusOK)
	expect("Europe/London", "14:00", "10:00")
	if after := e.scalar(bookingRow, booking["id"]); after != before {
		t.Fatalf("the booking changed: %s, was %s", after, before)
	}

	// Saved booking hours survive new opening hours of the card.
	saveHours("Europe/London", "08:00", "12:00")
	e.patchCard(admin, pointID, `"opening_hours_rules":`+week("13:00", "20:00"), http.StatusOK)
	expect("Europe/London", "08:00", "19:00")
}

func TestAdminPhotoRemoval(t *testing.T) {
	e := newEnv(t, nil)
	admin := e.person("admin")
	pointID := e.point("Zdjęcie", e.phone())
	path := "/api/v1/admin/service-points/" + pointID
	name := "00000000-0000-4000-8000-000000000001.png"
	if err := os.WriteFile(filepath.Join(e.uploadDir, name), pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	e.exec(`UPDATE auto_service_points SET image_url = $2 WHERE id = $1::uuid`, pointID, "/uploads/"+name)
	current := e.call(admin, "GET", path, "", http.StatusOK)
	e.call(admin, "DELETE", path+"/photo", `{"updated_at":"2020-01-01T00:00:00Z"}`, http.StatusConflict)
	removed := e.call(admin, "DELETE", path+"/photo", fmt.Sprintf(`{"updated_at":%q}`, current["updated_at"]), http.StatusOK)
	if removed["image_url"] != nil {
		t.Fatalf("image_url = %v", removed["image_url"])
	}
	if _, err := os.Stat(filepath.Join(e.uploadDir, name)); !os.IsNotExist(err) {
		t.Fatalf("the file stayed on disk: %v", err)
	}
}

func TestAdminOffersAndMembers(t *testing.T) {
	e := newEnv(t, nil)
	admin, owner, staff := e.person("admin"), e.person(), e.person()
	pointID := e.point("Cennik", e.phone())
	path := "/api/v1/admin/service-points/" + pointID
	offer := func(name string, price int) string {
		return fmt.Sprintf(`"work_id":%q,"name":%q,"description":"","duration_minutes":60,"price_kind":"exact",
			"price_minor":%d,"price_to_minor":null,"currency":"PLN","price_includes":"labor","price_conditions":"","is_active":true`,
			e.tag("specialization", "general-maintenance"), name, price)
	}
	// The card has no owner yet.
	created := e.call(admin, "POST", path+"/services", "{"+offer("Przegląd", 10000)+"}", http.StatusCreated)
	if by := e.scalar(`SELECT price_updated_by::text FROM services WHERE id = $1::uuid`, created["id"]); by != admin.id {
		t.Fatalf("price_updated_by = %s", by)
	}
	replace := path + "/services/" + created["id"].(string)
	e.call(admin, "PUT", replace, fmt.Sprintf(`{"updated_at":%q,%s}`, created["updated_at"], offer("Przegląd", 12000)), http.StatusOK)
	e.call(admin, "PUT", replace, fmt.Sprintf(`{"updated_at":%q,%s}`, created["updated_at"], offer("Przegląd", 13000)), http.StatusConflict)

	e.claim(owner, pointID)
	e.join(owner, staff, pointID, "staff")
	ownPath := "/api/v1/service/points/" + pointID + "/services"
	if list := items(e.call(staff, "GET", ownPath, "", http.StatusOK)); len(list) != 1 {
		t.Fatalf("staff see %d services", len(list))
	}
	e.call(staff, "POST", ownPath, "{"+offer("Inna", 1)+"}", http.StatusForbidden)
	e.call(staff, "PUT", ownPath+"/"+created["id"].(string), fmt.Sprintf(`{"updated_at":%q,%s}`, created["updated_at"], offer("Inna", 1)), http.StatusForbidden)

	members := e.call(admin, "GET", path, "", http.StatusOK)["members"].([]any)
	if len(members) != 2 || members[0].(map[string]any)["phone"] != owner.phone || members[0].(map[string]any)["role"] != "owner" {
		t.Fatalf("members = %v", members)
	}
}
