// Package connecttest checks connecting a service end to end over HTTP: phone
// claims, creation, access and appeals share the same people and cards.
package connecttest

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/httpserver"
	"pasat/apps/api/internal/searchindex"
)

const (
	testSecret = "connect-integration-test-secret-at-least-32-bytes"
	testCode   = "424242"
)

type env struct {
	t          *testing.T
	pool       *pgxpool.Pool
	server     *httptest.Server
	tokens     *auth.TokenManager
	uploadDir  string
	privateDir string
	run        string
	next       int
}

type person struct{ id, phone, token string }

func newEnv(t *testing.T, change func(*config.Config)) *env {
	t.Helper()
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run connection scenarios")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{
		t: t, pool: pool, tokens: auth.NewTokenManager(testSecret),
		uploadDir: t.TempDir(), privateDir: t.TempDir(),
		run: fmt.Sprintf("%07d", time.Now().UnixNano()/1000%10_000_000),
	}
	cfg := &config.Config{
		DatabaseURL: databaseURL, AllowedOrigins: []string{"http://localhost"}, Environment: "development",
		AuthTokenSecret: testSecret, OTPTestCode: testCode, UploadDir: e.uploadDir, PrivateDir: e.privateDir,
	}
	if change != nil {
		change(cfg)
	}
	e.server = httptest.NewServer(httpserver.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool))
	t.Cleanup(e.server.Close)
	// Every test starts with free sending limits: all requests share one address.
	e.exec(`DELETE FROM service_point_claim_codes`)
	return e
}

func (e *env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
}

func (e *env) scalar(sql string, args ...any) string {
	e.t.Helper()
	var value string
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&value); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return value
}

func (e *env) phone() string {
	e.next++
	return fmt.Sprintf("+48%s%02d", e.run, e.next)
}

func (e *env) person(roles ...string) person {
	e.t.Helper()
	p := person{phone: e.phone()}
	p.id = e.scalar(`INSERT INTO users (phone) VALUES ($1) RETURNING id::text`, p.phone)
	for _, role := range roles {
		e.exec(`INSERT INTO user_roles (user_id, role) VALUES ($1::uuid, $2)`, p.id, role)
	}
	session := e.scalar(`
		INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, sha256(convert_to($1::text, 'UTF8')), now() + interval '1 hour') RETURNING id::text
	`, p.id)
	token, err := e.tokens.Issue(p.id, session, roles)
	if err != nil {
		e.t.Fatal(err)
	}
	p.token = token
	return p
}

func (e *env) point(name, phone string) string {
	e.t.Helper()
	id := e.scalar(`
		INSERT INTO auto_service_points (name, category, phone, phone_normalized, address, city, location, time_zone)
		VALUES ($1, 'car_repair', $2, $2, 'ul. Testowa 1', 'Łódź', ST_SetSRID(ST_MakePoint(19.45, 51.76), 4326)::geography, 'Europe/Warsaw')
		RETURNING id::text
	`, name+" "+e.run, phone)
	e.exec(`INSERT INTO service_point_phones (auto_service_point_id, phone, is_primary) VALUES ($1::uuid, $2, true)`, id, phone)
	if err := pgx.BeginFunc(context.Background(), e.pool, func(tx pgx.Tx) error {
		return searchindex.Points(context.Background(), tx, id)
	}); err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *env) phoneID(pointID string) string {
	e.t.Helper()
	return e.scalar(`SELECT id::text FROM service_point_phones WHERE auto_service_point_id = $1::uuid AND is_primary`, pointID)
}

func (e *env) call(who person, method, path, body string, want int) map[string]any {
	e.t.Helper()
	status, data := e.send(who, method, path, "application/json", []byte(body))
	if status != want {
		e.t.Fatalf("%s %s: status = %d, want %d; body: %s", method, path, status, want, data)
	}
	result := map[string]any{}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &result); err != nil {
			e.t.Fatalf("decode %s: %v", data, err)
		}
	}
	return result
}

func (e *env) send(who person, method, path, contentType string, body []byte) (int, []byte) {
	req, err := http.NewRequest(method, e.server.URL+path, bytes.NewReader(body))
	if err != nil {
		panic(err)
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", contentType)
	}
	if who.token != "" {
		req.Header.Set("Authorization", "Bearer "+who.token)
	}
	resp, err := e.server.Client().Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data
}

func (e *env) requestCode(who person, pointID string) string {
	e.t.Helper()
	sent := e.call(who, "POST", "/api/v1/service/claimable-points/"+pointID+"/code",
		fmt.Sprintf(`{"phone_id":%q}`, e.phoneID(pointID)), http.StatusAccepted)
	return sent["challenge_id"].(string)
}

func verifyBody(challenge, code string) string {
	return fmt.Sprintf(`{"challenge_id":%q,"code":%q}`, challenge, code)
}

func (e *env) claim(who person, pointID string) {
	e.t.Helper()
	challenge := e.requestCode(who, pointID)
	e.call(who, "POST", "/api/v1/service/claimable-points/"+pointID+"/verify", verifyBody(challenge, testCode), http.StatusOK)
}

func items(result map[string]any) []map[string]any {
	list := []map[string]any{}
	for _, item := range result["items"].([]any) {
		list = append(list, item.(map[string]any))
	}
	return list
}

func TestClaimByPhoneCode(t *testing.T) {
	e := newEnv(t, nil)
	owner, other := e.person(), e.person()
	phone := e.phone()
	pointID := e.point("Żółty Warsztat", phone)

	// Search ignores Polish accents, never returns the full number and needs sign-in.
	for _, query := range []string{"zolty+warsztat+" + e.run, "warsztat+" + e.run + "+lodz", strings.TrimPrefix(phone, "+48")} {
		found := items(e.call(owner, "GET", "/api/v1/service/claimable-points?q="+query, "", http.StatusOK))
		if len(found) != 1 || found[0]["id"] != pointID || found[0]["ownership"] != "free" {
			t.Fatalf("search %q = %v", query, found)
		}
		text, _ := json.Marshal(found[0]["phones"])
		if strings.Contains(string(text), phone[3:10]) {
			t.Fatalf("the number is not masked: %s", text)
		}
	}
	e.call(owner, "GET", "/api/v1/service/claimable-points?q=x", "", http.StatusBadRequest)
	e.call(person{}, "GET", "/api/v1/service/claimable-points?q=warsztat", "", http.StatusUnauthorized)

	challenge := e.requestCode(owner, pointID)
	verify := "/api/v1/service/claimable-points/" + pointID + "/verify"
	// The code is bound to the account, the card and the number.
	e.call(other, "POST", verify, verifyBody(challenge, testCode), http.StatusBadRequest)
	otherPoint := e.point("Inny", e.phone())
	e.call(owner, "POST", "/api/v1/service/claimable-points/"+otherPoint+"/verify", verifyBody(challenge, testCode), http.StatusBadRequest)
	e.call(owner, "POST", verify, verifyBody(challenge, "000000"), http.StatusBadRequest)
	if stored := e.scalar(`SELECT encode(code_hash, 'hex') FROM service_point_claim_codes WHERE id = $1::uuid`, challenge); strings.Contains(stored, "343234323432") {
		t.Fatal("the code is stored in plain text")
	}

	claim := e.call(owner, "POST", verify, verifyBody(challenge, testCode), http.StatusOK)
	if claim["status"] != "approved" || claim["verification_method"] != "phone_code" || claim["reviewer_id"] != "" {
		t.Fatalf("unexpected claim: %v", claim)
	}
	points := items(e.call(owner, "GET", "/api/v1/service/points", "", http.StatusOK))
	if len(points) != 1 || points[0]["membership_role"] != "owner" || points[0]["claim_status"] != "claimed" {
		t.Fatalf("the cabinet did not open: %v", points)
	}
	if event := e.scalar(`SELECT event FROM service_point_access_history WHERE auto_service_point_id = $1::uuid`, pointID); event != "claimed_by_phone" {
		t.Fatalf("history event = %s", event)
	}
	// The phone claim works once, also for a used code.
	e.call(owner, "POST", verify, verifyBody(challenge, testCode), http.StatusBadRequest)
	e.call(other, "POST", "/api/v1/service/claimable-points/"+pointID+"/code", fmt.Sprintf(`{"phone_id":%q}`, e.phoneID(pointID)), http.StatusConflict)
	if found := items(e.call(other, "GET", "/api/v1/service/claimable-points?q="+strings.TrimPrefix(phone, "+48"), "", http.StatusOK)); found[0]["ownership"] != "owned" {
		t.Fatalf("ownership for others = %v", found[0]["ownership"])
	}
}

func TestClaimCodeForChangedPhoneIsRefused(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.person()
	pointID := e.point("Zmiana", e.phone())
	challenge := e.requestCode(owner, pointID)
	e.patchCard(e.person("admin"), pointID, fmt.Sprintf(`"phone":%q`, e.phone()), http.StatusOK)
	e.call(owner, "POST", "/api/v1/service/claimable-points/"+pointID+"/verify", verifyBody(challenge, testCode), http.StatusBadRequest)
}

func TestConcurrentPhoneClaimsHaveOneWinner(t *testing.T) {
	e := newEnv(t, nil)
	pointID := e.point("Wyścig", e.phone())
	const rivals = 5
	people, challenges := make([]person, rivals), make([]string, rivals)
	for index := range people {
		people[index] = e.person()
		challenges[index] = e.requestCode(people[index], pointID)
	}
	statuses := make([]int, rivals)
	var group sync.WaitGroup
	for index := range people {
		group.Go(func() {
			statuses[index], _ = e.send(people[index], "POST", "/api/v1/service/claimable-points/"+pointID+"/verify",
				"application/json", []byte(verifyBody(challenges[index], testCode)))
		})
	}
	group.Wait()
	counts := map[int]int{}
	for _, status := range statuses {
		counts[status]++
	}
	if counts[http.StatusOK] != 1 || counts[http.StatusConflict] != rivals-1 {
		t.Fatalf("statuses = %v", counts)
	}
	if owners := e.scalar(`SELECT count(*)::text FROM auto_service_point_memberships WHERE auto_service_point_id = $1::uuid`, pointID); owners != "1" {
		t.Fatalf("owners = %s", owners)
	}
}

func TestClaimCodeLimits(t *testing.T) {
	e := newEnv(t, nil)
	pointID := e.point("Limity", e.phone())
	codePath := "/api/v1/service/claimable-points/" + pointID + "/code"
	codeBody := fmt.Sprintf(`{"phone_id":%q}`, e.phoneID(pointID))

	// Five wrong attempts burn the code, then even the right one is refused.
	owner := e.person()
	challenge := e.requestCode(owner, pointID)
	verify := "/api/v1/service/claimable-points/" + pointID + "/verify"
	for range 4 {
		e.call(owner, "POST", verify, verifyBody(challenge, "000000"), http.StatusBadRequest)
	}
	e.call(owner, "POST", verify, verifyBody(challenge, "000000"), http.StatusTooManyRequests)
	e.call(owner, "POST", verify, verifyBody(challenge, testCode), http.StatusTooManyRequests)
	// Too soon for another one.
	e.call(owner, "POST", codePath, codeBody, http.StatusTooManyRequests)

	// An expired code is refused.
	late := e.person()
	expired := e.requestCode(late, pointID)
	e.exec(`UPDATE service_point_claim_codes SET created_at = now() - interval '20 minutes', expires_at = now() - interval '10 minutes' WHERE id = $1::uuid`, expired)
	e.call(late, "POST", verify, verifyBody(expired, testCode), http.StatusBadRequest)

	// The number accepts five codes an hour whoever asks for them.
	for range 3 {
		e.requestCode(e.person(), pointID)
	}
	e.call(e.person(), "POST", codePath, codeBody, http.StatusTooManyRequests)

	// The account accepts five codes an hour over all cards.
	collector := e.person()
	for range 5 {
		e.requestCode(collector, e.point("Limit konta", e.phone()))
	}
	last := e.point("Limit konta", e.phone())
	e.call(collector, "POST", "/api/v1/service/claimable-points/"+last+"/code", fmt.Sprintf(`{"phone_id":%q}`, e.phoneID(last)), http.StatusTooManyRequests)

	// The address accepts twenty codes an hour: ten were sent above.
	for range 10 {
		e.requestCode(e.person(), e.point("Limit adresu", e.phone()))
	}
	e.call(e.person(), "POST", "/api/v1/service/claimable-points/"+last+"/code", fmt.Sprintf(`{"phone_id":%q}`, e.phoneID(last)), http.StatusTooManyRequests)

	// The card accepts ten codes an hour over all its numbers and addresses.
	e.exec(`DELETE FROM service_point_claim_codes`)
	e.exec(`
		INSERT INTO service_point_claim_codes (auto_service_point_id, user_id, phone, ip_hash, code_hash, expires_at)
		SELECT $1::uuid, $2::uuid, '+4811122' || lpad(n::text, 4, '0'), sha256(n::text::bytea), sha256('x'), now() + interval '1 minute'
		FROM generate_series(1, 10) n
	`, last, owner.id)
	e.call(e.person(), "POST", "/api/v1/service/claimable-points/"+last+"/code", fmt.Sprintf(`{"phone_id":%q}`, e.phoneID(last)), http.StatusTooManyRequests)
}

func TestPhoneClaimsAreRefusedInProductionWithoutSender(t *testing.T) {
	// OTPTestCode is set on purpose: production must ignore it.
	e := newEnv(t, func(cfg *config.Config) { cfg.Environment = "production" })
	who := e.person()
	pointID := e.point("Produkcja", e.phone())
	found := e.call(who, "GET", "/api/v1/service/claimable-points/"+pointID, "", http.StatusOK)
	if found["phone_claims_available"] != false {
		t.Fatalf("phone claims look available: %v", found)
	}
	e.call(who, "POST", "/api/v1/service/claimable-points/"+pointID+"/code", fmt.Sprintf(`{"phone_id":%q}`, e.phoneID(pointID)), http.StatusServiceUnavailable)
	e.call(who, "POST", "/api/v1/service/claimable-points/"+pointID+"/verify", verifyBody(pointID, testCode), http.StatusServiceUnavailable)
}

// newPointBody places every run of the tests somewhere else, so that services
// left by earlier runs are not duplicates.
func (e *env) newPointBody(name, phone, extra string) string {
	return fmt.Sprintf(`{"name":%q,"category":"tyres","address":"ul. Nowa 5","city":"Łódź %s","phone":%q,
		"latitude":%s.%s,"longitude":19.4501,"time_zone":"Europe/Warsaw"%s}`, name, e.run, phone, "5"+e.run[:1], e.run[1:], extra)
}

func TestCreateServiceAndDuplicates(t *testing.T) {
	e := newEnv(t, nil)
	owner, rival := e.person(), e.person()
	phone := e.phone()
	name := "Opony Kowalski " + e.run

	e.call(person{}, "POST", "/api/v1/service/points", e.newPointBody(name, phone, ""), http.StatusUnauthorized)
	e.call(owner, "POST", "/api/v1/service/points", strings.Replace(e.newPointBody(name, phone, ""), `"Europe/Warsaw"`, `""`, 1), http.StatusBadRequest)
	e.call(owner, "POST", "/api/v1/service/points", e.newPointBody(name, "", ""), http.StatusBadRequest)
	e.call(owner, "POST", "/api/v1/service/points", e.newPointBody(name, phone, `,"claim_status":"claimed"`), http.StatusBadRequest)

	created := e.call(owner, "POST", "/api/v1/service/points", e.newPointBody(name, phone, `,"location_approximate":true`), http.StatusCreated)
	pointID := created["id"].(string)
	if created["membership_role"] != "owner" || created["claim_status"] != "claimed" ||
		created["verification_status"] != "unverified" || created["time_zone"] != "Europe/Warsaw" ||
		fmt.Sprint(created["quality_flags"]) != "[approximate_location]" {
		t.Fatalf("unexpected created service: %v", created)
	}
	e.call(person{}, "GET", "/api/v1/auto-service-points/"+pointID, "", http.StatusOK)

	// The same phone, written differently, and a similar name nearby are found.
	spaced := phone[:3] + " " + phone[3:6] + "-" + phone[6:]
	for _, check := range []struct{ body, reason string }{
		{e.newPointBody("Zupełnie inna nazwa", spaced, ""), "phone"},
		{e.newPointBody("Auto Serwis opony KOWALSKI "+e.run, e.phone(), ""), "name"},
	} {
		found := items(e.call(rival, "POST", "/api/v1/service/points/duplicates", check.body, http.StatusOK))
		if len(found) != 1 || found[0]["id"] != pointID || found[0]["reason"] != check.reason {
			t.Fatalf("duplicates by %s = %v", check.reason, found)
		}
		e.call(rival, "POST", "/api/v1/service/points", check.body, http.StatusConflict)
	}
	if found := items(e.call(rival, "POST", "/api/v1/service/points/duplicates", e.newPointBody("Myjnia Bielik", e.phone(), ""), http.StatusOK)); len(found) != 0 {
		t.Fatalf("unrelated service is reported: %v", found)
	}
	// After seeing the list the person may still create a different service.
	e.call(rival, "POST", "/api/v1/service/points", e.newPointBody("Zupełnie inna nazwa", phone, `,"ignore_duplicates":true`), http.StatusCreated)
	// Nobody can take the created card by phone.
	e.call(rival, "POST", "/api/v1/service/claimable-points/"+pointID+"/code", fmt.Sprintf(`{"phone_id":%q}`, e.phoneID(pointID)), http.StatusConflict)

	// The owner corrects the place later.
	moved := e.call(owner, "PUT", "/api/v1/service/points/"+pointID+"/location",
		fmt.Sprintf(`{"updated_at":%q,"address":"ul. Nowa 7","city":"Łódź","latitude":51.77,"longitude":19.46}`, created["updated_at"]), http.StatusOK)
	if moved["address"] != "ul. Nowa 7" || moved["latitude"] != 51.77 || fmt.Sprint(moved["quality_flags"]) != "[]" {
		t.Fatalf("location was not corrected: %v", moved)
	}
	e.call(rival, "PUT", "/api/v1/service/points/"+pointID+"/location",
		fmt.Sprintf(`{"updated_at":%q,"address":"x","city":"x"}`, moved["updated_at"]), http.StatusNotFound)
}

func TestConcurrentCreationMakesOneCard(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.person()
	body := []byte(e.newPointBody("Podwójny klik "+e.run, e.phone(), ""))
	statuses := make([]int, 3)
	var group sync.WaitGroup
	for index := range statuses {
		group.Go(func() {
			statuses[index], _ = e.send(owner, "POST", "/api/v1/service/points", "application/json", body)
		})
	}
	group.Wait()
	created := 0
	for _, status := range statuses {
		if status == http.StatusCreated {
			created++
		}
	}
	if created != 1 {
		t.Fatalf("statuses = %v", statuses)
	}
}

func TestPhonesFollowTheCard(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.person()
	pointID := e.point("Telefony", e.phone())
	e.claim(owner, pointID)
	path := "/api/v1/service/points/" + pointID + "/phones"
	extra := e.phone()
	e.call(owner, "POST", path, fmt.Sprintf(`{"phone":%q,"label":"Приёмка"}`, extra), http.StatusOK)
	e.call(owner, "POST", path, fmt.Sprintf(`{"phone":%q,"label":""}`, extra), http.StatusConflict)

	// A new public number replaces the old primary one and keeps the others.
	replacement := e.phone()
	card := e.call(owner, "GET", "/api/v1/service/points/"+pointID, "", http.StatusOK)
	e.call(owner, "PATCH", "/api/v1/service/points/"+pointID, fmt.Sprintf(`{"updated_at":%q,"phone":%q}`, card["updated_at"], replacement), http.StatusOK)
	list := items(e.call(owner, "GET", path, "", http.StatusOK))
	if len(list) != 2 || list[0]["phone"] != replacement || list[0]["is_primary"] != true || list[1]["phone"] != extra {
		t.Fatalf("phones = %v", list)
	}
	e.call(owner, "DELETE", path+"/"+list[0]["id"].(string), "", http.StatusNotFound)
	e.call(owner, "DELETE", path+"/"+list[1]["id"].(string), "", http.StatusOK)
	e.call(e.person(), "GET", path, "", http.StatusNotFound)
	e.call(e.person("admin"), "GET", "/api/v1/admin/service-points/"+pointID+"/phones", "", http.StatusOK)
}

func (e *env) join(owner, who person, pointID, role string) {
	e.t.Helper()
	e.call(owner, "POST", "/api/v1/service/points/"+pointID+"/invitations", fmt.Sprintf(`{"phone":%q,"role":%q}`, who.phone, role), http.StatusCreated)
	e.call(who, "GET", "/api/v1/service/points", "", http.StatusOK)
}

func TestAccessRules(t *testing.T) {
	e := newEnv(t, nil)
	owner, manager, staff, stranger := e.person(), e.person(), e.person(), e.person()
	pointID := e.point("Dostęp", e.phone())
	e.claim(owner, pointID)
	base := "/api/v1/service/points/" + pointID

	// An invitation waits for the person and works when they open the cabinet.
	summary := func(who person) string {
		result := e.call(who, "GET", "/api/v1/service/summary", "", http.StatusOK)
		return fmt.Sprintf("%v/%v", result["points"], result["invitations"])
	}
	e.call(owner, "POST", base+"/invitations", fmt.Sprintf(`{"phone":%q,"role":"manager"}`, manager.phone), http.StatusCreated)
	if got := summary(manager); got != "0/1" {
		t.Fatalf("summary before opening = %s", got)
	}
	e.call(manager, "GET", base, "", http.StatusNotFound)
	if points := items(e.call(manager, "GET", "/api/v1/service/points", "", http.StatusOK)); len(points) != 1 || points[0]["membership_role"] != "manager" {
		t.Fatalf("invitation was not activated: %v", points)
	}
	if got := summary(manager); got != "1/0" {
		t.Fatalf("summary after opening = %s", got)
	}
	e.join(owner, staff, pointID, "staff")
	e.call(owner, "POST", base+"/invitations", fmt.Sprintf(`{"phone":%q,"role":"staff"}`, staff.phone), http.StatusConflict)
	e.call(owner, "POST", base+"/invitations", fmt.Sprintf(`{"phone":%q,"role":"owner"}`, stranger.phone), http.StatusBadRequest)

	// A number without an account waits until somebody signs in with it.
	futurePhone := e.phone()
	invitation := e.call(owner, "POST", base+"/invitations", fmt.Sprintf(`{"phone":%q,"role":"staff"}`, futurePhone), http.StatusCreated)
	if invitation["message_sent"] != true {
		t.Fatalf("the first invitation: %v", invitation)
	}
	e.call(owner, "DELETE", base+"/invitations/"+invitation["id"].(string), "", http.StatusNoContent)
	e.call(owner, "DELETE", base+"/invitations/"+invitation["id"].(string), "", http.StatusNotFound)
	// The daily limit for one number: the invitation works, and the owner is told to pass it on.
	invitation = e.call(owner, "POST", base+"/invitations", fmt.Sprintf(`{"phone":%q,"role":"staff"}`, futurePhone), http.StatusCreated)
	if invitation["message_sent"] != false {
		t.Fatalf("a repeated invitation: %v", invitation)
	}
	e.call(owner, "DELETE", base+"/invitations/"+invitation["id"].(string), "", http.StatusNoContent)

	// Only the owner manages access; strangers do not learn that the card has a cabinet.
	for _, check := range []struct {
		who  person
		want int
	}{{manager, http.StatusForbidden}, {staff, http.StatusForbidden}, {stranger, http.StatusNotFound}, {person{}, http.StatusUnauthorized}} {
		e.call(check.who, "GET", base+"/members", "", check.want)
		e.call(check.who, "POST", base+"/invitations", `{"phone":"+48700700700","role":"staff"}`, check.want)
		e.call(check.who, "PATCH", base+"/members/"+owner.id, `{"role":"staff"}`, check.want)
		e.call(check.who, "DELETE", base+"/members/"+owner.id, "", check.want)
		e.call(check.who, "GET", base+"/appeals", "", check.want)
	}

	// Managers edit the card, staff only see it.
	updatedAt := e.call(manager, "GET", base, "", http.StatusOK)["updated_at"]
	edit := fmt.Sprintf(`{"updated_at":%q,"description":"x"}`, updatedAt)
	e.call(staff, "GET", base, "", http.StatusOK)
	e.call(staff, "PATCH", base, edit, http.StatusForbidden)
	e.call(staff, "GET", base+"/phones", "", http.StatusForbidden)
	e.call(stranger, "PATCH", base, edit, http.StatusNotFound)
	e.call(manager, "PATCH", base, edit, http.StatusOK)

	// The last owner cannot leave or lose the role.
	e.call(owner, "DELETE", base+"/members/"+owner.id, "", http.StatusConflict)
	e.call(owner, "PATCH", base+"/members/"+owner.id, `{"role":"manager"}`, http.StatusConflict)
	e.call(owner, "PATCH", base+"/members/"+manager.id, `{"role":"owner"}`, http.StatusNoContent)

	// Two owners removing each other at the same time leave one of them.
	var group sync.WaitGroup
	statuses := make([]int, 2)
	for index, pair := range [][2]person{{owner, manager}, {manager, owner}} {
		group.Go(func() {
			statuses[index], _ = e.send(pair[0], "DELETE", base+"/members/"+pair[1].id, "application/json", nil)
		})
	}
	group.Wait()
	if left := e.scalar(`SELECT count(*)::text FROM auto_service_point_memberships WHERE auto_service_point_id = $1::uuid AND role = 'owner' AND status = 'active'`, pointID); left != "1" {
		t.Fatalf("owners left = %s, statuses = %v", left, statuses)
	}

	// Everybody else may leave, and access ends at once.
	e.call(staff, "DELETE", base+"/members/"+staff.id, "", http.StatusNoContent)
	e.call(staff, "GET", base, "", http.StatusNotFound)
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

var pdfBytes = []byte("%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n")

func (e *env) appeal(who person, pointID string, files map[string][]byte) (int, map[string]any) {
	e.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, value := range map[string]string{
		"point_id": pointID, "position": "Директор", "comment": "Это мой сервис, номер больше не работает.",
	} {
		_ = writer.WriteField(name, value)
	}
	for name, data := range files {
		part, _ := writer.CreateFormFile("documents", name)
		_, _ = part.Write(data)
	}
	_ = writer.Close()
	status, data := e.send(who, "POST", "/api/v1/service/appeals", writer.FormDataContentType(), body.Bytes())
	result := map[string]any{}
	_ = json.Unmarshal(data, &result)
	return status, result
}

func (e *env) adminAppeal(admin person, id string) map[string]any {
	e.t.Helper()
	for _, status := range []string{"open", "approved", "declined"} {
		for _, item := range items(e.call(admin, "GET", "/api/v1/admin/appeals?status="+status, "", http.StatusOK)) {
			if item["id"] == id {
				return item
			}
		}
	}
	e.t.Fatalf("appeal %s is not in the queue", id)
	return nil
}

func TestAppealTransfersOwnership(t *testing.T) {
	e := newEnv(t, nil)
	admin, oldOwner, applicant, staff, rival := e.person("admin"), e.person(), e.person(), e.person(), e.person()
	pointID := e.point("Spór", e.phone())
	e.claim(oldOwner, pointID)
	e.join(oldOwner, staff, pointID, "staff")
	e.call(oldOwner, "POST", "/api/v1/service/points/"+pointID+"/invitations", fmt.Sprintf(`{"phone":%q,"role":"manager"}`, e.phone()), http.StatusCreated)

	files := map[string][]byte{"../../договор.exe": pdfBytes, "photo.png": pngBytes(t)}
	status, created := e.appeal(applicant, pointID, files)
	if status != http.StatusCreated || created["status"] != "sent" || created["owner_deadline"] == nil {
		t.Fatalf("appeal = %d %v", status, created)
	}
	appealID := created["id"].(string)
	if status, _ := e.appeal(applicant, pointID, files); status != http.StatusConflict {
		t.Fatalf("second open appeal = %d", status)
	}
	if status, _ := e.appeal(oldOwner, pointID, files); status != http.StatusConflict {
		t.Fatalf("appeal of the owner = %d", status)
	}
	if status, _ := e.appeal(rival, pointID, files); status != http.StatusCreated {
		t.Fatalf("appeal of another person = %d", status)
	}

	adminPath := "/api/v1/admin/appeals/" + appealID
	decision := func(comment string) string {
		return fmt.Sprintf(`{"version":%v,"comment":%q}`, e.adminAppeal(admin, appealID)["version"], comment)
	}
	// The owner is asked first and the administrator cannot skip that.
	e.call(admin, "POST", adminPath+"/approve", decision("Документы верны"), http.StatusConflict)
	e.call(applicant, "POST", adminPath+"/approve", `{"version":1,"comment":""}`, http.StatusForbidden)
	e.call(admin, "POST", adminPath+"/review", decision(""), http.StatusNoContent)
	if own := items(e.call(applicant, "GET", "/api/v1/service/appeals", "", http.StatusOK)); own[0]["status"] != "under_review" {
		t.Fatalf("status for the applicant = %v", own[0]["status"])
	}

	e.notified(oldOwner, "appeal.owner_asked", 2) // two people have applied
	e.notified(staff, "appeal.owner_asked", 0)
	asked, _ := json.Marshal(e.call(oldOwner, "GET", "/api/v1/service/points/"+pointID+"/appeals", "", http.StatusOK))
	if strings.Contains(string(asked), applicant.phone) || strings.Contains(string(asked), "договор") || strings.Contains(string(asked), "Директор") {
		t.Fatalf("the owner sees private data of the applicant: %s", asked)
	}
	response := "/api/v1/service/points/" + pointID + "/appeals/" + appealID + "/response"
	e.call(staff, "POST", response, `{"comment":"Мы здесь работаем"}`, http.StatusForbidden)
	e.call(applicant, "POST", response, `{"comment":"Мы здесь работаем"}`, http.StatusNotFound)
	e.call(oldOwner, "POST", response, `{"comment":"Мы здесь работаем"}`, http.StatusNoContent)
	e.call(oldOwner, "POST", response, `{"comment":"Ещё раз"}`, http.StatusConflict)

	item := e.adminAppeal(admin, appealID)
	if item["can_approve"] != true || item["owner_response"] != "Мы здесь работаем" || item["applicant_phone"] != applicant.phone {
		t.Fatalf("administrator does not see both sides: %v", item)
	}
	// Nothing has changed hands before the decision.
	e.call(oldOwner, "GET", "/api/v1/service/points/"+pointID+"/members", "", http.StatusOK)
	e.call(admin, "POST", adminPath+"/approve", decision("Документы верны"), http.StatusNoContent)

	e.call(oldOwner, "GET", "/api/v1/service/points/"+pointID, "", http.StatusNotFound)
	access := e.call(applicant, "GET", "/api/v1/service/points/"+pointID+"/members", "", http.StatusOK)
	if len(access["members"].([]any)) != 2 || len(access["invitations"].([]any)) != 0 {
		t.Fatalf("access after the transfer = %v", access)
	}
	events := e.scalar(`SELECT string_agg(event, ',' ORDER BY id) FROM service_point_access_history WHERE auto_service_point_id = $1::uuid`, pointID)
	if !strings.HasSuffix(events, "ownership_lost,ownership_received") {
		t.Fatalf("history = %s", events)
	}
	e.call(admin, "POST", adminPath+"/decline", `{"version":9,"comment":"поздно"}`, http.StatusConflict)

	e.queued("service.invited", pointID, 2)
	e.queued("appeal.owner_asked", pointID, 3) // two appeals, then the new owner about the rival
	e.queued("appeal.approved", pointID, 1)
	e.queued("appeal.ownership_lost", pointID, 1)

	// The other applicant now disputes with the new owner, who must be asked.
	for _, other := range items(e.call(admin, "GET", "/api/v1/admin/appeals", "", http.StatusOK)) {
		if other["applicant_phone"] == rival.phone && other["can_approve"] != false {
			t.Fatalf("the new owner was not asked: %v", other)
		}
	}
}

// notified counts the in-app messages of one kind that the person can read.
func (e *env) notified(who person, kind string, want int) {
	e.t.Helper()
	found := 0
	for _, item := range items(e.call(who, "GET", "/api/v1/notifications", "", http.StatusOK)) {
		if item["kind"] == kind {
			found++
		}
	}
	if found != want {
		e.t.Fatalf("%s: %d messages, want %d", kind, found, want)
	}
}

// queued counts the messages of one kind that wait to be sent outside the site.
func (e *env) queued(kind, pointID string, want int) {
	e.t.Helper()
	got := e.scalar(`
		SELECT count(*)::text FROM outbox_events e
		LEFT JOIN service_point_invitations i ON i.id = e.aggregate_id
		WHERE e.event_type = $1 AND $2::text IN (e.payload->>'point_id', i.auto_service_point_id::text)
	`, kind, pointID)
	if got != fmt.Sprint(want) {
		e.t.Fatalf("%s: %s queued messages, want %d", kind, got, want)
	}
}

func TestAppealWithoutOwnerAndDecline(t *testing.T) {
	e := newEnv(t, nil)
	admin, applicant, quick := e.person("admin"), e.person(), e.person()
	files := map[string][]byte{"a.pdf": pdfBytes}

	free := e.point("Bez właściciela", e.phone())
	_, created := e.appeal(applicant, free, files)
	path := "/api/v1/admin/appeals/" + created["id"].(string)
	// Someone claims the card by phone meanwhile: the new owner must be asked.
	e.claim(quick, free)
	e.call(admin, "POST", path+"/approve", `{"version":1,"comment":""}`, http.StatusConflict)
	item := e.adminAppeal(admin, created["id"].(string))
	if item["owner_deadline"] == nil || item["can_approve"] != false {
		t.Fatalf("the owner was not asked: %v", item)
	}
	e.exec(`UPDATE ownership_appeals SET owner_deadline = now() - interval '1 minute' WHERE id = $1::uuid`, created["id"])
	e.call(admin, "POST", path+"/decline", fmt.Sprintf(`{"version":%v,"comment":" "}`, item["version"]), http.StatusBadRequest)
	e.call(admin, "POST", path+"/decline", fmt.Sprintf(`{"version":%v,"comment":"Документ не читается"}`, item["version"]), http.StatusNoContent)
	own := items(e.call(applicant, "GET", "/api/v1/service/appeals", "", http.StatusOK))
	if own[0]["status"] != "declined" || own[0]["decision_comment"] != "Документ не читается" {
		t.Fatalf("the applicant does not see the reason: %v", own[0])
	}
	e.call(quick, "GET", "/api/v1/service/points/"+free, "", http.StatusOK)
	e.notified(quick, "appeal.owner_asked", 1)
	e.notified(applicant, "appeal.declined", 1)
	e.queued("appeal.owner_asked", free, 1)
	e.queued("appeal.declined", free, 1)

	// Without an owner the decision needs no waiting. A silent owner loses after the deadline.
	empty := e.point("Pusty", e.phone())
	_, second := e.appeal(applicant, empty, files)
	e.call(admin, "POST", "/api/v1/admin/appeals/"+second["id"].(string)+"/approve", `{"version":1,"comment":""}`, http.StatusNoContent)
	e.call(applicant, "GET", "/api/v1/service/points/"+empty+"/members", "", http.StatusOK)
	_, third := e.appeal(quick, empty, files)
	e.exec(`UPDATE ownership_appeals SET owner_deadline = now() - interval '1 minute' WHERE id = $1::uuid`, third["id"])
	e.call(admin, "POST", "/api/v1/admin/appeals/"+third["id"].(string)+"/approve", `{"version":1,"comment":""}`, http.StatusNoContent)
	e.call(applicant, "GET", "/api/v1/service/points/"+empty, "", http.StatusNotFound)
	e.notified(applicant, "appeal.approved", 1)
	e.notified(applicant, "appeal.ownership_lost", 1)
	e.notified(quick, "appeal.approved", 1)
}

func TestAppealDocumentsArePrivate(t *testing.T) {
	e := newEnv(t, nil)
	admin, owner, applicant := e.person("admin"), e.person(), e.person()
	pointID := e.point("Dokumenty", e.phone())
	e.claim(owner, pointID)

	for name, files := range map[string]map[string][]byte{
		"no documents": {},
		"html as pdf":  {"a.pdf": []byte("<html><script>alert(1)</script></html>")},
		"cut png":      {"a.png": pngBytes(t)[:12]},
		"cut pdf":      {"a.pdf": []byte("%PDF-1.4\n")},
	} {
		if status, _ := e.appeal(applicant, pointID, files); status != http.StatusBadRequest {
			t.Fatalf("%s = %d", name, status)
		}
	}
	big := append(append([]byte("%PDF-1.4\n"), make([]byte, 10<<20)...), []byte("%%EOF")...)
	if status, _ := e.appeal(applicant, pointID, map[string][]byte{"big.pdf": big}); status != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized document = %d", status)
	}
	if left, _ := os.ReadDir(e.privateDir); len(left) != 0 {
		t.Fatalf("refused documents were stored: %v", left)
	}

	status, created := e.appeal(applicant, pointID, map[string][]byte{`..\..\до"говор.html`: pdfBytes})
	if status != http.StatusCreated {
		t.Fatalf("appeal = %d", status)
	}
	stored, _ := os.ReadDir(e.privateDir)
	public, _ := os.ReadDir(e.uploadDir)
	if len(stored) != 1 || len(public) != 0 {
		t.Fatalf("private files = %v, public files = %v", stored, public)
	}
	if info, _ := stored[0].Info(); info.Mode().Perm() != 0o600 {
		t.Fatalf("document mode = %v", info.Mode())
	}
	item := e.adminAppeal(admin, created["id"].(string))
	document := item["documents"].([]any)[0].(map[string]any)
	if document["name"] != "договор.pdf" {
		t.Fatalf("document name = %v", document["name"])
	}
	path := "/api/v1/admin/appeals/" + created["id"].(string) + "/documents/" + document["id"].(string)
	for _, check := range []struct {
		who  person
		want int
	}{{person{}, http.StatusUnauthorized}, {applicant, http.StatusForbidden}, {owner, http.StatusForbidden}, {admin, http.StatusOK}} {
		status, data := e.send(check.who, "GET", path, "", nil)
		if status != check.want || (status == http.StatusOK && !bytes.Equal(data, pdfBytes)) {
			t.Fatalf("document = %d, want %d", status, check.want)
		}
	}
	if status, _ := e.send(admin, "GET", "/uploads/"+stored[0].Name(), "", nil); status != http.StatusNotFound {
		t.Fatalf("the document is public: %d", status)
	}

	// Documents disappear 90 days after the decision, the appeal stays.
	e.exec(`UPDATE ownership_appeals SET status = 'declined', decision_comment = 'x', reviewer_id = $2::uuid, decided_at = now() - interval '91 days' WHERE id = $1::uuid`, created["id"], admin.id)
	if item := e.adminAppeal(admin, created["id"].(string)); len(item["documents"].([]any)) != 0 {
		t.Fatalf("expired documents are listed: %v", item["documents"])
	}
	if left, _ := os.ReadDir(e.privateDir); len(left) != 0 {
		t.Fatalf("expired documents were kept: %v", left)
	}
}

func TestAppealPhotosLoseMetadata(t *testing.T) {
	e := newEnv(t, nil)
	pointID := e.point("Metadane", e.phone())
	// A text chunk before IEND, the way cameras and editors store comments.
	text := []byte("tEXtComment\x00GPS 51.76 19.45")
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(text)-4))
	chunk = binary.BigEndian.AppendUint32(append(chunk, text...), crc32.ChecksumIEEE(text))
	clean := pngBytes(t)
	end := len(clean) - 12
	dirty := slices.Concat(clean[:end], chunk, clean[end:])
	if status, body := e.appeal(e.person(), pointID, map[string][]byte{"photo.png": dirty}); status != http.StatusCreated {
		t.Fatalf("appeal = %d, %v", status, body)
	}
	files, _ := os.ReadDir(e.privateDir)
	if len(files) != 1 {
		t.Fatalf("stored files = %v", files)
	}
	stored, err := os.ReadFile(filepath.Join(e.privateDir, files[0].Name()))
	if err != nil || bytes.Contains(stored, []byte("GPS")) {
		t.Fatalf("metadata was kept: %q, %v", stored, err)
	}
	if _, err := png.Decode(bytes.NewReader(stored)); err != nil {
		t.Fatal(err)
	}
}

func TestAdminMovesAndHidesService(t *testing.T) {
	e := newEnv(t, nil)
	admin, owner := e.person("admin"), e.person()
	pointID := e.point("Ukryty", e.phone())
	e.claim(owner, pointID)
	path := "/api/v1/admin/service-points/" + pointID
	patch := func(body string, want int) map[string]any {
		t.Helper()
		current := e.call(admin, "GET", path, "", http.StatusOK)
		return e.call(admin, "PATCH", path, fmt.Sprintf(`{"updated_at":%q,%s}`, current["updated_at"], body), want)
	}
	moved := patch(`"address":"ul. Nowa 9","city":"Warszawa","latitude":52.2,"longitude":21.0`, http.StatusOK)
	if moved["address"] != "ul. Nowa 9" || moved["city"] != "Warszawa" || moved["latitude"] != 52.2 {
		t.Fatalf("service was not moved: %v", moved)
	}
	patch(`"latitude":52.3`, http.StatusBadRequest)
	patch(`"address":" "`, http.StatusBadRequest)

	patch(`"is_active":false`, http.StatusOK)
	e.call(person{}, "GET", "/api/v1/auto-service-points/"+pointID, "", http.StatusNotFound)
	hidden := false
	for _, item := range items(e.call(admin, "GET", "/api/v1/admin/service-points/hidden", "", http.StatusOK)) {
		hidden = hidden || item["id"] == pointID
	}
	if !hidden {
		t.Fatal("the hidden service is not listed for administrators")
	}
	e.call(owner, "GET", path, "", http.StatusForbidden)
	e.call(owner, "GET", "/api/v1/admin/service-points/hidden", "", http.StatusForbidden)
	e.call(owner, "GET", "/api/v1/service/points/"+pointID, "", http.StatusOK)
	patch(`"is_active":true`, http.StatusOK)
	e.call(person{}, "GET", "/api/v1/auto-service-points/"+pointID, "", http.StatusOK)
}

func TestLostAccessDisconnectsTelegram(t *testing.T) {
	e := newEnv(t, nil)
	owner, worker := e.person(), e.person()
	pointID := e.point("Telegram", e.phone())
	e.claim(owner, pointID)
	e.join(owner, worker, pointID, "staff")
	for index, who := range []person{owner, worker} {
		e.exec(`INSERT INTO telegram_connections (auto_service_point_id, user_id, chat_id) VALUES ($1::uuid, $2::uuid, $3)`,
			pointID, who.id, time.Now().UnixNano()+int64(index))
	}
	e.call(owner, "DELETE", "/api/v1/service/points/"+pointID+"/members/"+worker.id, "", http.StatusNoContent)
	left := e.scalar(`SELECT string_agg(user_id::text, ',') FROM telegram_connections WHERE auto_service_point_id = $1::uuid`, pointID)
	if left != owner.id {
		t.Fatalf("connections left: %s, want only %s", left, owner.id)
	}
}
