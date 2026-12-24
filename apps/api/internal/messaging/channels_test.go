package messaging

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSMSGatewayRequestAndErrors(t *testing.T) {
	status, body := http.StatusOK, `{"count":1}`
	var form map[string][]string
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form, authorization = r.PostForm, r.Header.Get("Authorization")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	sender := NewSMS("production", SMSConfig{URL: server.URL, Token: "gateway-secret", From: "Garage"}, slog.Default())
	message := Message{To: "+48501002003", Text: "Запись 26.12", Purpose: PurposeVisit}
	if err := sender.Send(context.Background(), message); err != nil {
		t.Fatal(err)
	}
	if form["to"][0] != message.To || form["message"][0] != message.Text || form["from"][0] != "Garage" || authorization != "Bearer gateway-secret" {
		t.Fatalf("unexpected request: %v %q", form, authorization)
	}
	for _, test := range []struct {
		status    int
		body      string
		permanent bool
	}{{500, "", false}, {401, "", false}, {302, "", false}, {400, "", true}, {200, `{"error":101}`, false}} {
		status, body = test.status, test.body
		var refused *DeliveryError
		if err := sender.Send(context.Background(), message); !errors.As(err, &refused) || refused.Permanent != test.permanent {
			t.Fatalf("status %d: unexpected error %#v", test.status, err)
		}
	}
}

func TestErrorsNeverContainTheToken(t *testing.T) {
	const token = "123456:very-secret"
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	telegram := NewTelegram(server.URL, token)
	err := telegram.Send(context.Background(), Message{To: "42", Text: "text"})
	if err == nil || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "http") {
		t.Fatalf("unsafe error: %v", err)
	}
}

func TestTelegramReportsLimitsAndBlockedBot(t *testing.T) {
	status, body := 429, `{"ok":false,"description":"Too Many Requests","parameters":{"retry_after":7}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	telegram := NewTelegram(server.URL, "1:a")
	var refused *DeliveryError
	if err := telegram.Send(context.Background(), Message{To: "42"}); !errors.As(err, &refused) || refused.RetryAfter != 7*time.Second || refused.Permanent {
		t.Fatalf("unexpected limit error: %#v", err)
	}
	status, body = 403, `{"ok":false,"description":"Forbidden: bot was blocked by the user"}`
	if err := telegram.Send(context.Background(), Message{To: "42"}); !errors.As(err, &refused) || !refused.RecipientGone {
		t.Fatalf("unexpected blocked error: %#v", err)
	}
}

func TestDevelopmentKeepsCodesWorkingAndMasksThem(t *testing.T) {
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, nil))
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	code := Message{To: "+48501002003", Text: "654321 — код для входа", Purpose: PurposeLoginCode}
	for _, url := range []string{"", dead.URL} {
		if err := NewSMS("development", SMSConfig{URL: url}, logger).Send(context.Background(), code); err != nil {
			t.Fatalf("gateway %q: %v", url, err)
		}
	}
	if strings.Contains(log.String(), "654321") || strings.Contains(log.String(), "501002003") {
		t.Fatalf("the log shows a code or a phone: %s", log.String())
	}
	if NewSMS("production", SMSConfig{}, logger) != nil {
		t.Fatal("production must have no sender without a gateway")
	}
}
