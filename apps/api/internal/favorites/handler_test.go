package favorites

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestRequestPointID(t *testing.T) {
	t.Parallel()
	for _, testCase := range []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "valid", value: "7ab32609-0ddf-45cb-b502-6f701058451b"},
		{name: "uppercase", value: "7AB32609-0DDF-45CB-B502-6F701058451B"},
		{name: "not UUID", value: "not-a-uuid", wantErr: true},
		{name: "empty", value: "", wantErr: true},
		{name: "UUID with suffix", value: "7ab32609-0ddf-45cb-b502-6f701058451b-extra", wantErr: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			e := echo.New()
			c := e.NewContext(httptest.NewRequest(http.MethodPut, "/api/v1/favorites/"+testCase.value, nil), httptest.NewRecorder())
			c.SetParamNames("point_id")
			c.SetParamValues(testCase.value)
			pointID, err := requestPointID(c)
			if testCase.wantErr {
				if err == nil {
					t.Fatal("requestPointID() unexpectedly succeeded")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if pointID != testCase.value {
				t.Fatalf("requestPointID() = %q, want %q", pointID, testCase.value)
			}
		})
	}
}
