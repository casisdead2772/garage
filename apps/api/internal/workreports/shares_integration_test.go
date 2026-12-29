package workreports_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pasat/apps/api/internal/workreports"
)

func (e *env) shared(token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/shared-work-report", nil)
	req.Header.Set("Work-Report-Token", token)
	recorder := httptest.NewRecorder()
	e.server.ServeHTTP(recorder, req)
	return recorder
}

func TestReportLink(t *testing.T) {
	e := newEnv(t)
	// The service does not have to know the phone.
	guest := object{"customer_name": "Гость Тайный", "customer_phone": "", "vehicle_description": "Skoda Octavia", "vehicle_plate": "WX 12345"}
	report := call[workreports.ServiceReport](e, e.staff, http.MethodPost, e.reports(""), guest, 201)
	path := e.reports("/" + report.ID + "/share")
	call[any](e, e.staff, http.MethodPost, path, object{}, 409)
	call[any](e, e.staff, http.MethodPost, e.reports("/"+report.ID+"/send"), input(report, e.tag("oil-change"), 10000, 50000), 200)
	call[any](e, e.driver, http.MethodPost, path, object{}, 404)
	link := call[workreports.ReportShare](e, e.staff, http.MethodPost, path, object{}, 201)

	answer := e.shared(link.Token)
	if answer.Code != 200 || !strings.Contains(answer.Body.String(), "Замена масла") || !strings.Contains(answer.Body.String(), `"is_claimed":false`) {
		t.Fatalf("shared report = %d: %s", answer.Code, answer.Body)
	}
	for _, private := range []string{"Тайный", "customer", "WX"} {
		if strings.Contains(answer.Body.String(), private) {
			t.Fatalf("the link shows %q: %s", private, answer.Body)
		}
	}
	if code := e.shared("wrong").Code; code != 404 {
		t.Fatalf("wrong link = %d", code)
	}

	claim := func(u user, status int) {
		t.Helper()
		call[any](e, u, http.MethodPost, "my/work-reports/claim", object{"token": link.Token}, status)
	}
	claim(e.driver, 200)
	claim(e.driver, 200)
	claim(e.user(), 409)
	call[workreports.DriverReport](e, e.driver, http.MethodGet, "my/work-reports/"+report.ID, nil, 200)

	e.value(`UPDATE work_order_shares SET expires_at = now() - interval '1 minute' WHERE work_order_id = $1::uuid RETURNING id::text`, report.ID)
	if code := e.shared(link.Token).Code; code != 404 {
		t.Fatalf("expired link = %d", code)
	}
	claim(e.driver, 404)
}
