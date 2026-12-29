package dictionary

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func TestDictionary(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run dictionary scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	d := New(pool)
	e := echo.New()
	refuse := func(echo.HandlerFunc) echo.HandlerFunc {
		return func(echo.Context) error { return echo.ErrUnauthorized }
	}
	d.Register(e, refuse)
	works := func() []workResponse {
		recorder := httptest.NewRecorder()
		e.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/dictionary/works", nil))
		var list listResponse[workResponse]
		if err := json.Unmarshal(recorder.Body.Bytes(), &list); err != nil || recorder.Code != http.StatusOK {
			t.Fatalf("status %d: %v", recorder.Code, err)
		}
		return list.Items
	}

	items := works()
	if len(items) < 60 {
		t.Fatalf("works = %d, want the whole reference list", len(items))
	}
	if !slices.IsSortedFunc(items, func(a, b workResponse) int { return groupOrder(a.WorkGroup) - groupOrder(b.WorkGroup) }) {
		t.Error("works are not sorted by group")
	}

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		path := "/api/v1/admin/tags"
		if method == http.MethodPost {
			path += "/" + items[0].ID + "/aliases"
		}
		recorder := httptest.NewRecorder()
		e.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("%s %s = %d without a session", method, path, recorder.Code)
		}
	}

	const text = "Проверочный синоним"
	alias, err := d.addAlias(ctx, items[0].ID, aliasInput{Alias: text, Locale: "ru"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(works()[0].Aliases, text) {
		t.Error("a new alias is not visible at once")
	}
	if _, err := d.addAlias(ctx, items[0].ID, aliasInput{Alias: "проверочный  СИНОНИМ!", Locale: "ru"}); err == nil {
		t.Error("the same alias was added twice")
	}
	if err := d.deleteAlias(ctx, items[0].ID, alias.ID); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(works()[0].Aliases, text) {
		t.Error("a removed alias is still visible")
	}
}
