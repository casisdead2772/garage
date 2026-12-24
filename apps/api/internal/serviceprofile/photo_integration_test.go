package serviceprofile_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/httpserver"
)

var generatedPhotoURLPattern = regexp.MustCompile(`^/uploads/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\.(jpg|png|webp)$`)

func TestServicePointPhotoHTTPScenarios(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run service point photo HTTP integration scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	pointID := createPoint(t, pool, "service-point-photo-integration")
	tokens := auth.NewTokenManager(integrationSecret)
	owner := createActor(t, pool, tokens, "service_staff", 201)
	manager := createActor(t, pool, tokens, "service_staff", 202)
	staff := createActor(t, pool, tokens, "service_staff", 203)
	outsider := createActor(t, pool, tokens, "service_staff", 204)
	admin := createActor(t, pool, tokens, "admin", 205)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM auto_service_points WHERE id = $1::uuid`, pointID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, []string{owner.id, manager.id, staff.id, outsider.id, admin.id})
	})
	addMembership(t, pool, pointID, owner.id, "owner")
	addMembership(t, pool, pointID, manager.id, "manager")
	addMembership(t, pool, pointID, staff.id, "staff")

	uploadDir := t.TempDir()
	cfg := &config.Config{
		DatabaseURL: databaseURL, AllowedOrigins: []string{"http://localhost"}, Environment: "test",
		AuthTokenSecret: integrationSecret, UploadDir: uploadDir,
	}
	server := httptest.NewServer(httpserver.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool))
	defer server.Close()
	client := server.Client()
	serviceURL := server.URL + "/api/v1/service/points/" + pointID
	servicePhotoURL := serviceURL + "/photo"
	adminPhotoURL := server.URL + "/api/v1/admin/service-points/" + pointID + "/photo"

	getPoint := func() cabinetPoint {
		t.Helper()
		status, body := apiRequest(client, http.MethodGet, serviceURL, owner.token, nil)
		assertStatus(t, status, body, http.StatusOK)
		var point cabinetPoint
		decodeJSON(t, body, &point)
		var raw map[string]any
		decodeJSON(t, body, &raw)
		value, exists := raw["image_url"]
		if !exists || (value == nil) != (point.ImageURL == nil) {
			t.Fatalf("service Point does not contain nullable image_url: %s", body)
		}
		return point
	}
	assertUploadCount := func(expected int) {
		t.Helper()
		entries, err := os.ReadDir(uploadDir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != expected {
			names := make([]string, 0, len(entries))
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			t.Fatalf("upload directory contains %v, want %d files", names, expected)
		}
	}
	assertFileExists := func(imageURL string) string {
		t.Helper()
		if !generatedPhotoURLPattern.MatchString(imageURL) {
			t.Fatalf("image_url = %q, want generated /uploads URL", imageURL)
		}
		path := filepath.Join(uploadDir, strings.TrimPrefix(imageURL, "/uploads/"))
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stored photo %q: %v", imageURL, err)
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 != 0 {
			t.Fatalf("stored photo is not a non-executable regular file: %v", info.Mode())
		}
		return path
	}

	current := getPoint()
	pngData := integrationPNG(t)
	jpegData := integrationJPEG(t)
	status, body := uploadPhoto(client, servicePhotoURL, "", current.UpdatedAt, "photo.png", "image/png", pngData)
	assertStatus(t, status, body, http.StatusUnauthorized)
	status, body = uploadPhoto(client, servicePhotoURL, outsider.token, current.UpdatedAt, "photo.png", "image/png", pngData)
	assertStatus(t, status, body, http.StatusNotFound)
	status, body = uploadPhoto(client, servicePhotoURL, admin.token, current.UpdatedAt, "photo.png", "image/png", pngData)
	assertStatus(t, status, body, http.StatusNotFound)
	status, body = uploadPhoto(client, adminPhotoURL, owner.token, current.UpdatedAt, "photo.png", "image/png", pngData)
	assertStatus(t, status, body, http.StatusForbidden)
	status, body = uploadPhoto(client, adminPhotoURL, "", current.UpdatedAt, "photo.png", "image/png", pngData)
	assertStatus(t, status, body, http.StatusUnauthorized)
	assertUploadCount(0)

	// Staff only see the card.
	status, body = uploadPhoto(client, servicePhotoURL, staff.token, current.UpdatedAt, "photo.png", "image/png", pngData)
	assertStatus(t, status, body, http.StatusForbidden)
	assertUploadCount(0)

	// Managers can upload. The client filename and MIME deliberately lie; content wins.
	status, body = uploadPhoto(client, servicePhotoURL, manager.token, current.UpdatedAt, "script.svg", "image/svg+xml", pngData)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	if current.ImageURL == nil || !strings.HasSuffix(*current.ImageURL, ".png") || current.MembershipRole != "manager" {
		t.Fatalf("unexpected manager photo response: %s", body)
	}
	firstPath := assertFileExists(*current.ImageURL)
	assertUploadCount(1)

	resp, err := client.Get(server.URL + *current.ImageURL)
	if err != nil {
		t.Fatal(err)
	}
	served, readErr := io.ReadAll(resp.Body)
	resp.Body.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	assertStatus(t, resp.StatusCode, served, http.StatusOK)
	if !bytes.Equal(served, pngData) || resp.Header.Get(echoHeaderContentType) != "image/png" ||
		resp.Header.Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("unsafe or incorrect upload response: headers=%v", resp.Header)
	}
	for _, filename := range []string{"not-generated.png", ".gitkeep", "123e4567-e89b-12d3-a456-426614174000.png"} {
		status, body = apiRequest(client, http.MethodGet, server.URL+"/uploads/"+filename, "", nil)
		assertStatus(t, status, body, http.StatusNotFound)
	}

	// Force a database error after the new file is written: rollback must not
	// leave an orphan, replace the current URL or remove the current file.
	if _, err := pool.Exec(ctx, `
		CREATE FUNCTION reject_photo_update_for_integration() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'forced photo update failure'; END; $$
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		CREATE TRIGGER reject_photo_update_for_integration BEFORE UPDATE OF image_url ON auto_service_points
		FOR EACH ROW EXECUTE FUNCTION reject_photo_update_for_integration()
	`); err != nil {
		t.Fatal(err)
	}
	status, body = uploadPhoto(client, servicePhotoURL, owner.token, current.UpdatedAt, "rollback.jpg", "image/jpeg", jpegData)
	assertStatus(t, status, body, http.StatusInternalServerError)
	if !bytes.Contains(body, []byte(`"code":"internal_error"`)) || bytes.Contains(body, []byte("forced photo update failure")) {
		t.Fatalf("database failure leaked internals or used the wrong envelope: %s", body)
	}
	assertUploadCount(1)
	if _, err := os.Stat(firstPath); err != nil {
		t.Fatalf("failed database update removed the current photo: %v", err)
	}
	if _, err := pool.Exec(ctx, `DROP TRIGGER reject_photo_update_for_integration ON auto_service_points`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DROP FUNCTION reject_photo_update_for_integration()`); err != nil {
		t.Fatal(err)
	}

	staleVersion := current.UpdatedAt
	status, body = uploadPhoto(client, servicePhotoURL, owner.token, staleVersion, "replacement.txt", "text/plain", jpegData)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	if current.ImageURL == nil || !strings.HasSuffix(*current.ImageURL, ".jpg") {
		t.Fatalf("JPEG replacement did not use generated extension: %s", body)
	}
	secondPath := assertFileExists(*current.ImageURL)
	if _, err := os.Stat(firstPath); !errorsIsNotExist(err) {
		t.Fatalf("previous generated photo was not removed after commit: %v", err)
	}
	assertUploadCount(1)

	status, body = uploadPhoto(client, servicePhotoURL, manager.token, staleVersion, "stale.jpg", "image/jpeg", jpegData)
	assertStatus(t, status, body, http.StatusConflict)
	assertUploadCount(1)
	if _, err := os.Stat(secondPath); err != nil {
		t.Fatalf("stale upload removed the current photo: %v", err)
	}

	for _, test := range []struct {
		name        string
		filename    string
		contentType string
		data        []byte
		extra       []integrationMultipartPart
		status      int
	}{
		{name: "GIF", filename: "fake.png", contentType: "image/png", data: []byte("GIF89a unsupported"), status: http.StatusBadRequest},
		{name: "SVG", filename: "fake.jpg", contentType: "image/jpeg", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), status: http.StatusBadRequest},
		{name: "extra form", filename: "photo.png", data: pngData, extra: []integrationMultipartPart{{name: "description", data: []byte("not allowed")}}, status: http.StatusBadRequest},
		{name: "extra file", filename: "photo.png", data: pngData, extra: []integrationMultipartPart{{name: "second", filename: "second.png", data: pngData}}, status: http.StatusBadRequest},
		{name: "oversized", filename: "photo.png", data: make([]byte, 5<<20+1), status: http.StatusRequestEntityTooLarge},
	} {
		t.Run(test.name, func(t *testing.T) {
			status, body = uploadPhoto(client, servicePhotoURL, owner.token, current.UpdatedAt, test.filename, test.contentType, test.data, test.extra...)
			assertStatus(t, status, body, test.status)
			assertUploadCount(1)
		})
	}
	if !bytes.Contains(body, []byte(`"code":"payload_too_large"`)) {
		t.Fatalf("413 does not use the unified payload_too_large error: %s", body)
	}

	// Exactly 5 MiB is accepted; trailing data does not change a valid JPEG header/config.
	exactMaximum := append([]byte(nil), jpegData...)
	exactMaximum = append(exactMaximum, make([]byte, (5<<20)-len(exactMaximum))...)
	status, body = uploadPhoto(client, servicePhotoURL, manager.token, current.UpdatedAt, "maximum.jpg", "image/jpeg", exactMaximum)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	assertFileExists(*current.ImageURL)
	assertUploadCount(1)

	status, body = uploadPhoto(client, adminPhotoURL, admin.token, current.UpdatedAt, "admin.png", "image/png", integrationWebP(t))
	assertStatus(t, status, body, http.StatusOK)
	current = cabinetPoint{}
	decodeJSON(t, body, &current)
	if current.ImageURL == nil || !strings.HasSuffix(*current.ImageURL, ".webp") || current.MembershipRole != "" {
		t.Fatalf("unexpected admin WebP response: %s", body)
	}
	var rawAdmin map[string]any
	decodeJSON(t, body, &rawAdmin)
	if _, exists := rawAdmin["membership_role"]; exists {
		t.Fatalf("admin photo response contains membership_role: %s", body)
	}
	assertFileExists(*current.ImageURL)
	assertUploadCount(1)

	status, body = apiRequest(client, http.MethodGet, server.URL+"/api/v1/auto-service-points/"+pointID, "", nil)
	assertStatus(t, status, body, http.StatusOK)
	var publicPoint cabinetPoint
	decodeJSON(t, body, &publicPoint)
	if publicPoint.ImageURL == nil || *publicPoint.ImageURL != *current.ImageURL {
		t.Fatalf("public catalog image_url = %v, want %q", publicPoint.ImageURL, *current.ImageURL)
	}

	// Non-generated legacy paths are preserved on the filesystem during replacement.
	legacyPath := filepath.Join(uploadDir, "not-generated.png")
	if err := os.WriteFile(legacyPath, []byte("keep"), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auto_service_points SET image_url = '/uploads/not-generated.png', updated_at = now() WHERE id = $1::uuid`, pointID); err != nil {
		t.Fatal(err)
	}
	current = getPoint()
	status, body = uploadPhoto(client, servicePhotoURL, owner.token, current.UpdatedAt, "photo.png", "image/png", pngData)
	assertStatus(t, status, body, http.StatusOK)
	decodeJSON(t, body, &current)
	if stored, err := os.ReadFile(legacyPath); err != nil || string(stored) != "keep" {
		t.Fatalf("non-generated old upload was removed: %v", err)
	}

	if _, err := pool.Exec(ctx, `UPDATE auto_service_point_memberships SET status = 'suspended' WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid`, pointID, staff.id); err != nil {
		t.Fatal(err)
	}
	status, body = uploadPhoto(client, servicePhotoURL, staff.token, current.UpdatedAt, "photo.png", "image/png", pngData)
	assertStatus(t, status, body, http.StatusNotFound)
}

type integrationMultipartPart struct {
	name        string
	filename    string
	contentType string
	data        []byte
}

func uploadPhoto(client *http.Client, url, token string, updatedAt time.Time, filename, contentType string, photo []byte, extra ...integrationMultipartPart) (int, []byte) {
	fields := []integrationMultipartPart{
		{name: "photo", filename: filename, contentType: contentType, data: photo},
		{name: "updated_at", data: []byte(updatedAt.Format(time.RFC3339Nano))},
	}
	fields = append(fields, extra...)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, field := range fields {
		var (
			part io.Writer
			err  error
		)
		if field.filename == "" {
			part, err = writer.CreateFormField(field.name)
		} else {
			header := textproto.MIMEHeader{}
			header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": field.name, "filename": field.filename}))
			if field.contentType == "" {
				field.contentType = "application/octet-stream"
			}
			header.Set(echoHeaderContentType, field.contentType)
			part, err = writer.CreatePart(header)
		}
		if err == nil {
			_, err = part.Write(field.data)
		}
		if err != nil {
			return 0, []byte(err.Error())
		}
	}
	if err := writer.Close(); err != nil {
		return 0, []byte(err.Error())
	}
	req, err := http.NewRequest(http.MethodPost, url, &body)
	if err != nil {
		return 0, []byte(err.Error())
	}
	req.Header.Set(echoHeaderContentType, writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, []byte(err.Error())
	}
	return resp.StatusCode, responseBody
}

func integrationJPEG(t *testing.T) []byte {
	t.Helper()
	var output bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 200, G: 20, B: 20, A: 255})
	if err := jpeg.Encode(&output, img, nil); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func integrationPNG(t *testing.T) []byte {
	t.Helper()
	var output bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 20, G: 100, B: 200, A: 255})
	if err := png.Encode(&output, img); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func integrationWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func errorsIsNotExist(err error) bool {
	return errors.Is(err, os.ErrNotExist)
}
