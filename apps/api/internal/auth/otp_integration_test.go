package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

const otpTestSecret = "otp-test-secret-that-is-at-least-32-bytes"

type countingSender struct {
	sent atomic.Int64
	fail atomic.Bool
}

func (s *countingSender) SendOTP(context.Context, string, string) error {
	if s.fail.Load() {
		return errors.New("provider is down")
	}
	s.sent.Add(1)
	return nil
}

type otpAPI struct {
	t      *testing.T
	pool   *pgxpool.Pool
	server *echo.Echo
	sender *countingSender
}

func newOTPAPI(t *testing.T, exposeTestCode bool) *otpAPI {
	t.Helper()
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run OTP integration tests")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	api := &otpAPI{t: t, pool: pool, server: echo.New(), sender: &countingSender{}}
	api.server.IPExtractor = IPExtractor(otpTestSecret)
	tokens := NewTokenManager(otpTestSecret)
	NewHandler(pool, tokens, api.sender, "654321", exposeTestCode).Register(api.server, RequireAuth(tokens, pool))
	return api
}

var otpSequence atomic.Int64

func (api *otpAPI) phone() string {
	phone := fmt.Sprintf("+485%08d", (time.Now().UnixNano()/1000+otpSequence.Add(1))%100000000)
	api.t.Cleanup(func() {
		ctx := context.Background()
		_, _ = api.pool.Exec(ctx, `DELETE FROM auth_otp_challenges WHERE phone = $1`, phone)
		_, _ = api.pool.Exec(ctx, `DELETE FROM users WHERE phone = $1`, phone)
	})
	return phone
}

// network returns an address that no other test uses.
func (api *otpAPI) network() string {
	value := time.Now().UnixNano()/1000 + otpSequence.Add(1)
	return fmt.Sprintf("2001:db8:%x:%x::1", (value>>16)&0xffff, value&0xffff)
}

func (api *otpAPI) post(path, ip string, payload map[string]string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/"+path, bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set(headerProxySecret, otpTestSecret)
	req.Header.Set(headerClientIP, ip)
	// A caller can always add this one; it must change nothing.
	req.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", otpSequence.Add(1)%250))
	recorder := httptest.NewRecorder()
	api.server.ServeHTTP(recorder, req)
	return recorder
}

func (api *otpAPI) request(phone, ip string, want int) string {
	api.t.Helper()
	response := api.post("request", ip, map[string]string{"phone": phone})
	if response.Code != want {
		api.t.Fatalf("OTP request = %d, want %d: %s", response.Code, want, response.Body)
	}
	if want == http.StatusTooManyRequests {
		if seconds, err := strconv.Atoi(response.Header().Get("Retry-After")); err != nil || seconds < 1 {
			api.t.Fatalf("Retry-After = %q", response.Header().Get("Retry-After"))
		}
		return ""
	}
	var body struct {
		ChallengeID string `json:"challenge_id"`
	}
	_ = json.Unmarshal(response.Body.Bytes(), &body)
	return body.ChallengeID
}

// age moves earlier requests into the past, as if the time had gone by.
func (api *otpAPI) age(phone, interval string) {
	api.t.Helper()
	if _, err := api.pool.Exec(context.Background(), `
		UPDATE auth_otp_challenges SET created_at = created_at - $2::text::interval WHERE phone = $1
	`, phone, interval); err != nil {
		api.t.Fatal(err)
	}
}

func TestOTPIntervalSurvivesUseOfTheCode(t *testing.T) {
	api := newOTPAPI(t, false)
	phone, ip := api.phone(), api.network()

	challenge := api.request(phone, ip, http.StatusAccepted)
	if again := api.request(phone, ip, http.StatusAccepted); again != challenge || api.sender.sent.Load() != 1 {
		t.Fatalf("a repeated request must reuse the code: %s, %s, sent %d", challenge, again, api.sender.sent.Load())
	}
	if response := api.post("verify", ip, map[string]string{"challenge_id": challenge, "code": "654321"}); response.Code != http.StatusOK {
		t.Fatalf("verify = %d: %s", response.Code, response.Body)
	}
	// A used code no longer resets the interval, even from another network.
	api.request(phone, api.network(), http.StatusTooManyRequests)
	api.age(phone, "31 seconds")
	api.request(phone, ip, http.StatusAccepted)
}

func TestOTPPhoneLimits(t *testing.T) {
	api := newOTPAPI(t, false)
	phone := api.phone()
	for index := range otpPhoneDayLimit {
		if index > 0 && index%otpPhoneHourLimit == 0 {
			api.request(phone, api.network(), http.StatusTooManyRequests)
			api.age(phone, "1 hour")
		}
		// Changing the network does not help.
		api.request(phone, api.network(), http.StatusAccepted)
		api.age(phone, "31 seconds")
	}
	api.age(phone, "2 hours")
	api.request(phone, api.network(), http.StatusTooManyRequests)
	api.age(phone, "1 day")
	api.request(phone, api.network(), http.StatusAccepted)

	var kept int
	if err := api.pool.QueryRow(context.Background(), `
		SELECT count(*) FROM auth_otp_challenges
		WHERE phone = $1 AND request_ip IS NOT NULL AND created_at < now() - interval '1 day'
	`, phone).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("%d old addresses are still stored, %v", kept, err)
	}
}

func TestOTPNetworkLimit(t *testing.T) {
	api := newOTPAPI(t, false)
	ip := api.network()
	for range otpIPHourLimit {
		api.request(api.phone(), ip, http.StatusAccepted)
	}
	api.request(api.phone(), ip, http.StatusTooManyRequests)
	api.request(api.phone(), ip+"234", http.StatusTooManyRequests) // the same /64
	api.request(api.phone(), api.network(), http.StatusAccepted)
}

func TestOTPLimitsHoldForParallelRequests(t *testing.T) {
	api := newOTPAPI(t, false)
	phone, ip := api.phone(), api.network()
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() { api.post("request", api.network(), map[string]string{"phone": phone}) })
	}
	wg.Wait()
	if sent := api.sender.sent.Load(); sent != 1 {
		t.Fatalf("parallel requests for one phone sent %d messages", sent)
	}

	phones := make([]string, otpIPHourLimit+10)
	for index := range phones {
		phones[index] = api.phone()
	}
	for _, next := range phones {
		wg.Go(func() { api.post("request", ip, map[string]string{"phone": next}) })
	}
	wg.Wait()
	if sent := api.sender.sent.Load() - 1; sent != otpIPHourLimit {
		t.Fatalf("parallel requests from one network sent %d messages, want %d", sent, otpIPHourLimit)
	}
}

func TestOTPFailedDeliveryIsCountedAndNotReused(t *testing.T) {
	api := newOTPAPI(t, false)
	phone, ip := api.phone(), api.network()
	api.sender.fail.Store(true)
	if response := api.post("request", ip, map[string]string{"phone": phone}); response.Code < 500 {
		t.Fatalf("failed delivery = %d", response.Code)
	}
	api.sender.fail.Store(false)
	api.request(phone, ip, http.StatusTooManyRequests)
}

func TestOTPCodeIsReturnedOnlyWhenAllowed(t *testing.T) {
	for _, expose := range []bool{false, true} {
		api := newOTPAPI(t, expose)
		response := api.post("request", api.network(), map[string]string{"phone": api.phone()})
		if response.Code != http.StatusAccepted || bytes.Contains(response.Body.Bytes(), []byte("654321")) != expose {
			t.Fatalf("expose=%v: %d %s", expose, response.Code, response.Body)
		}
	}
}
