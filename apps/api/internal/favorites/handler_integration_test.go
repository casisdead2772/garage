package favorites_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/httpserver"
)

const favoritesIntegrationSecret = "favorites-integration-test-secret-at-least-32-bytes"

type favoriteActor struct {
	id    string
	token string
}

func TestFavoritesHTTPScenarios(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run favorites PostgreSQL HTTP scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to integration database: %v", err)
	}

	userIDs := make([]string, 0, 2)
	pointIDs := make([]string, 0, 5)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if len(userIDs) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, userIDs); err != nil {
				t.Errorf("clean up favorite users: %v", err)
			}
		}
		if len(pointIDs) > 0 {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM auto_service_points WHERE id = ANY($1::uuid[])`, pointIDs); err != nil {
				t.Errorf("clean up favorite points: %v", err)
			}
		}
	})

	tokens := auth.NewTokenManager(favoritesIntegrationSecret)
	newActor := func(sequence int) favoriteActor {
		t.Helper()
		actor := createFavoriteActor(t, pool, tokens, sequence)
		userIDs = append(userIDs, actor.id)
		return actor
	}
	firstUser := newActor(1)
	secondUser := newActor(2)

	createPoint := func(suffix string, active bool) string {
		t.Helper()
		var pointID string
		if err := pool.QueryRow(ctx, `
			INSERT INTO auto_service_points (name, category, location, is_active)
			VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography, $2)
			RETURNING id::text
		`, "favorites-integration-"+suffix, active).Scan(&pointID); err != nil {
			t.Fatalf("create favorite point: %v", err)
		}
		pointIDs = append(pointIDs, pointID)
		return pointID
	}
	firstID := createPoint("first", true)
	secondID := createPoint("second", true)
	newestID := createPoint("newest", true)
	hiddenID := createPoint("hidden", true)
	inactiveID := createPoint("inactive", false)
	missingID := "00000000-0000-0000-0000-000000000001"

	e := httpserver.New(&config.Config{
		DatabaseURL: databaseURL, AllowedOrigins: []string{"http://localhost"}, Environment: "test",
		AuthTokenSecret: favoritesIntegrationSecret, SearchWeights: config.DefaultSearchWeights(),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)), pool)
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	client := server.Client()

	for _, testCase := range []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/api/v1/favorites"},
		{method: http.MethodPut, path: "/api/v1/favorites/" + firstID},
		{method: http.MethodDelete, path: "/api/v1/favorites/" + firstID},
	} {
		status, body := favoriteRequest(client, testCase.method, server.URL+testCase.path, "")
		assertFavoriteStatus(t, status, body, http.StatusUnauthorized)
	}
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		status, body := favoriteRequest(client, method, server.URL+"/api/v1/favorites/not-a-uuid", firstUser.token)
		assertFavoriteStatus(t, status, body, http.StatusBadRequest)
	}

	status, body := favoriteRequest(client, http.MethodPut, server.URL+"/api/v1/favorites/"+missingID, firstUser.token)
	assertFavoriteStatus(t, status, body, http.StatusNotFound)
	status, body = favoriteRequest(client, http.MethodPut, server.URL+"/api/v1/favorites/"+inactiveID, firstUser.token)
	assertFavoriteStatus(t, status, body, http.StatusNotFound)

	for range 2 {
		status, body = favoriteRequest(client, http.MethodPut, server.URL+"/api/v1/favorites/"+firstID, firstUser.token)
		assertFavoriteStatus(t, status, body, http.StatusNoContent)
		if len(body) != 0 {
			t.Fatalf("PUT favorite returned a body with 204: %s", body)
		}
	}
	var favoritesCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM service_favorites WHERE user_id = $1::uuid AND service_point_id = $2::uuid
	`, firstUser.id, firstID).Scan(&favoritesCount); err != nil {
		t.Fatal(err)
	}
	if favoritesCount != 1 {
		t.Fatalf("repeated PUT created %d favorites, want 1", favoritesCount)
	}

	for _, pointID := range []string{secondID, newestID, hiddenID} {
		status, body = favoriteRequest(client, http.MethodPut, server.URL+"/api/v1/favorites/"+pointID, firstUser.token)
		assertFavoriteStatus(t, status, body, http.StatusNoContent)
	}
	if _, err := pool.Exec(ctx, `UPDATE auto_service_points SET is_active = false WHERE id = $1::uuid`, hiddenID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE service_favorites SET created_at = '2026-01-01T00:00:00Z'
		WHERE user_id = $1::uuid AND service_point_id = ANY($2::uuid[])
	`, firstUser.id, []string{firstID, secondID}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE service_favorites SET created_at = '2026-01-02T00:00:00Z'
		WHERE user_id = $1::uuid AND service_point_id = $2::uuid
	`, firstUser.id, newestID); err != nil {
		t.Fatal(err)
	}

	tiedIDs := []string{firstID, secondID}
	sort.Strings(tiedIDs)
	assertFavoriteList(t, client, server.URL, firstUser.token, []string{newestID, tiedIDs[0], tiedIDs[1]})

	status, body = favoriteRequest(client, http.MethodPut, server.URL+"/api/v1/favorites/"+hiddenID, firstUser.token)
	assertFavoriteStatus(t, status, body, http.StatusNotFound)
	status, body = favoriteRequest(client, http.MethodPut, server.URL+"/api/v1/favorites/"+firstID, secondUser.token)
	assertFavoriteStatus(t, status, body, http.StatusNoContent)
	assertFavoriteList(t, client, server.URL, secondUser.token, []string{firstID})

	// Deleting another user's favorite is an idempotent no-op for this user.
	status, body = favoriteRequest(client, http.MethodDelete, server.URL+"/api/v1/favorites/"+secondID, secondUser.token)
	assertFavoriteStatus(t, status, body, http.StatusNoContent)
	assertFavoriteList(t, client, server.URL, firstUser.token, []string{newestID, tiedIDs[0], tiedIDs[1]})

	for range 2 {
		status, body = favoriteRequest(client, http.MethodDelete, server.URL+"/api/v1/favorites/"+firstID, firstUser.token)
		assertFavoriteStatus(t, status, body, http.StatusNoContent)
	}
	remainingTiedID := tiedIDs[0]
	if remainingTiedID == firstID {
		remainingTiedID = tiedIDs[1]
	}
	assertFavoriteList(t, client, server.URL, firstUser.token, []string{newestID, remainingTiedID})

	status, body = favoriteRequest(client, http.MethodDelete, server.URL+"/api/v1/favorites/"+hiddenID, firstUser.token)
	assertFavoriteStatus(t, status, body, http.StatusNoContent)
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM service_favorites WHERE user_id = $1::uuid AND service_point_id = $2::uuid
	`, firstUser.id, hiddenID).Scan(&favoritesCount); err != nil {
		t.Fatal(err)
	}
	if favoritesCount != 0 {
		t.Fatal("DELETE did not remove an inactive favorite")
	}
	status, body = favoriteRequest(client, http.MethodDelete, server.URL+"/api/v1/favorites/"+missingID, firstUser.token)
	assertFavoriteStatus(t, status, body, http.StatusNoContent)

	status, body = favoriteRequest(client, http.MethodDelete, server.URL+"/api/v1/favorites/"+firstID, secondUser.token)
	assertFavoriteStatus(t, status, body, http.StatusNoContent)
	assertFavoriteList(t, client, server.URL, secondUser.token, []string{})
}

func createFavoriteActor(t *testing.T, pool *pgxpool.Pool, tokens *auth.TokenManager, sequence int) favoriteActor {
	t.Helper()
	ctx := context.Background()
	phone := fmt.Sprintf("+48501%06d", (time.Now().UnixNano()/1000+int64(sequence))%10000000)
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (phone, display_name) VALUES ($1, 'Favorites integration') RETURNING id::text`, phone).Scan(&userID); err != nil {
		t.Fatalf("create favorite user: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1::uuid, 'client')`, userID); err != nil {
		t.Fatalf("grant favorite user role: %v", err)
	}
	hash := sha256.Sum256([]byte(userID + "favorites-integration"))
	var sessionID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + interval '1 hour') RETURNING id::text
	`, userID, hash[:]).Scan(&sessionID); err != nil {
		t.Fatalf("create favorite session: %v", err)
	}
	token, err := tokens.Issue(userID, sessionID, []string{"client"})
	if err != nil {
		t.Fatalf("issue favorite token: %v", err)
	}
	return favoriteActor{id: userID, token: token}
}

func favoriteRequest(client *http.Client, method, url, token string) (int, []byte) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return 0, []byte(err.Error())
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, []byte(err.Error())
	}
	return response.StatusCode, body
}

func assertFavoriteStatus(t *testing.T, actual int, body []byte, expected int) {
	t.Helper()
	if actual != expected {
		t.Fatalf("HTTP status = %d, want %d; body: %s", actual, expected, body)
	}
}

func assertFavoriteList(t *testing.T, client *http.Client, serverURL, token string, expected []string) {
	t.Helper()
	status, body := favoriteRequest(client, http.MethodGet, serverURL+"/api/v1/favorites", token)
	assertFavoriteStatus(t, status, body, http.StatusOK)
	var list struct {
		Items []string `json:"items"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatalf("decode favorites response %s: %v", body, err)
	}
	if list.Items == nil || !reflect.DeepEqual(list.Items, expected) {
		t.Fatalf("favorites = %#v, want %#v; body: %s", list.Items, expected, body)
	}
}
