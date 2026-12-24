package serviceprofile

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestDetectPhotoFormat(t *testing.T) {
	jpegData := testJPEG(t)
	pngData := testPNG(t)
	webpData := testWebP(t)
	for _, test := range []struct {
		name      string
		data      []byte
		extension string
	}{
		{name: "jpeg", data: jpegData, extension: "jpg"},
		{name: "png", data: pngData, extension: "png"},
		{name: "webp", data: webpData, extension: "webp"},
	} {
		t.Run(test.name, func(t *testing.T) {
			extension, err := detectPhotoFormat(test.data)
			if err != nil || extension != test.extension {
				t.Fatalf("detectPhotoFormat() = %q, %v; want %q", extension, err, test.extension)
			}
		})
	}

	gif := append([]byte("GIF89a"), jpegData...)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	truncatedJPEG := append([]byte(nil), jpegData[:12]...)
	truncatedPNG := append([]byte(nil), pngData[:20]...)
	invalidWebP := append([]byte(nil), webpData...)
	invalidWebP[4]++
	for name, data := range map[string][]byte{
		"gif": gif, "svg": svg, "truncated jpeg": truncatedJPEG,
		"truncated png": truncatedPNG, "invalid webp length": invalidWebP,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := detectPhotoFormat(data); httpErrorStatus(err) != http.StatusBadRequest {
				t.Fatalf("detectPhotoFormat() error = %v, want 400", err)
			}
		})
	}
}

func TestDecodePhotoMultipart(t *testing.T) {
	updatedAt := "2026-12-14T12:34:56.123456789Z"
	photo := multipartValue{name: "photo", filename: "avatar.svg", contentType: "image/svg+xml", data: testPNG(t)}
	version := multipartValue{name: "updated_at", data: []byte(updatedAt)}
	upload, err := decodePhotoMultipart(multipartRequest(t, photo, version))
	if err != nil {
		t.Fatal(err)
	}
	if upload.extension != "png" || !bytes.Equal(upload.data, photo.data) || upload.updatedAt.Format(time.RFC3339Nano) != updatedAt {
		t.Fatalf("unexpected decoded upload: extension=%q updated_at=%s", upload.extension, upload.updatedAt.Format(time.RFC3339Nano))
	}

	for _, test := range []struct {
		name   string
		fields []multipartValue
		status int
	}{
		{name: "missing version", fields: []multipartValue{photo}, status: http.StatusBadRequest},
		{name: "missing photo", fields: []multipartValue{version}, status: http.StatusBadRequest},
		{name: "extra field", fields: []multipartValue{photo, version, {name: "description", data: []byte("no")}}, status: http.StatusBadRequest},
		{name: "extra file", fields: []multipartValue{photo, version, {name: "attachment", filename: "other.png", data: testPNG(t)}}, status: http.StatusBadRequest},
		{name: "duplicate photo", fields: []multipartValue{photo, photo, version}, status: http.StatusBadRequest},
		{name: "duplicate version", fields: []multipartValue{photo, version, version}, status: http.StatusBadRequest},
		{name: "version as file", fields: []multipartValue{photo, {name: "updated_at", filename: "version.txt", data: []byte(updatedAt)}}, status: http.StatusBadRequest},
		{name: "photo as value", fields: []multipartValue{{name: "photo", data: testPNG(t)}, version}, status: http.StatusBadRequest},
		{name: "invalid version", fields: []multipartValue{photo, {name: "updated_at", data: []byte("yesterday")}}, status: http.StatusBadRequest},
		{name: "gif", fields: []multipartValue{{name: "photo", filename: "photo.png", contentType: "image/png", data: []byte("GIF89a not accepted")}, version}, status: http.StatusBadRequest},
		{name: "svg", fields: []multipartValue{{name: "photo", filename: "photo.jpg", contentType: "image/jpeg", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)}, version}, status: http.StatusBadRequest},
		{name: "oversized", fields: []multipartValue{{name: "photo", filename: "photo.png", data: make([]byte, maxPhotoSize+1)}, version}, status: http.StatusRequestEntityTooLarge},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := decodePhotoMultipart(multipartRequest(t, test.fields...))
			if httpErrorStatus(err) != test.status {
				t.Fatalf("decodePhotoMultipart() error = %v, want status %d", err, test.status)
			}
		})
	}
}

func TestGeneratedUploadNamesAndSafeOldPaths(t *testing.T) {
	first, err := generateUploadName("png")
	if err != nil {
		t.Fatal(err)
	}
	second, err := generateUploadName("png")
	if err != nil {
		t.Fatal(err)
	}
	if first == second || !generatedUploadNamePattern.MatchString(first) {
		t.Fatalf("generated names are not distinct UUIDv4 names: %q, %q", first, second)
	}

	uploadDir := t.TempDir()
	valid := "123e4567-e89b-42d3-a456-426614174000.jpg"
	path, ok := managedUploadPath(uploadDir, "/uploads/"+valid)
	if !ok || path != filepath.Join(uploadDir, valid) {
		t.Fatalf("valid generated upload path = %q, %v", path, ok)
	}
	for _, imageURL := range []string{
		"https://example.com/123e4567-e89b-42d3-a456-426614174000.jpg",
		"/uploads/../outside.jpg",
		"/uploads/not-generated.jpg",
		"/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
		"/uploads/123E4567-E89B-42D3-A456-426614174000.jpg",
		"/uploads/" + valid + "?download=1",
		"/uploads/" + valid + "/extra",
	} {
		if path, ok := managedUploadPath(uploadDir, imageURL); ok {
			t.Errorf("unsafe image URL %q resolved to %q", imageURL, path)
		}
	}
}

func TestWriteUploadFileIsNotExecutable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "123e4567-e89b-42d3-a456-426614174000.png")
	data := testPNG(t)
	if err := writeUploadFile(path, data); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 != 0 || info.Mode().Perm() != 0o640 {
		t.Fatalf("upload mode = %o, want 640 without executable bits", info.Mode().Perm())
	}
	actual, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(actual, data) {
		t.Fatalf("stored upload mismatch: %v", err)
	}
}

type multipartValue struct {
	name        string
	filename    string
	contentType string
	data        []byte
}

func multipartRequest(t *testing.T, fields ...multipartValue) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, field := range fields {
		var (
			part ioWriter
			err  error
		)
		if field.filename == "" {
			part, err = writer.CreateFormField(field.name)
		} else {
			disposition := mime.FormatMediaType("form-data", map[string]string{"name": field.name, "filename": field.filename})
			header := textproto.MIMEHeader{}
			header.Set("Content-Disposition", disposition)
			contentType := field.contentType
			if contentType == "" {
				contentType = "application/octet-stream"
			}
			header.Set("Content-Type", contentType)
			part, err = writer.CreatePart(header)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(field.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/service/points/id/photo", &body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	return req
}

type ioWriter interface {
	Write([]byte) (int, error)
}

func testJPEG(t *testing.T) []byte {
	t.Helper()
	var output bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 200, G: 20, B: 20, A: 255})
	if err := jpeg.Encode(&output, img, nil); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func testPNG(t *testing.T) []byte {
	t.Helper()
	var output bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 20, G: 100, B: 200, A: 255})
	if err := png.Encode(&output, img); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func testWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func httpErrorStatus(err error) int {
	if err == nil {
		return 0
	}
	if httpError, ok := err.(*echo.HTTPError); ok {
		return httpError.Code
	}
	panic(fmt.Sprintf("unexpected error type %T: %v", err, err))
}

func TestMultipartRequestRejectsNonMultipart(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/photo", strings.NewReader(`{"photo":"not-multipart"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	if _, err := decodePhotoMultipart(req); httpErrorStatus(err) != http.StatusBadRequest {
		t.Fatalf("decodePhotoMultipart() error = %v, want 400", err)
	}
}

func TestServeUploadRejectsSymlink(t *testing.T) {
	uploadDir := t.TempDir()
	outsidePath := filepath.Join(t.TempDir(), "outside.png")
	if err := os.WriteFile(outsidePath, testPNG(t), 0o640); err != nil {
		t.Fatal(err)
	}
	const filename = "123e4567-e89b-42d3-a456-426614174000.png"
	if err := os.Symlink(outsidePath, filepath.Join(uploadDir, filename)); err != nil {
		t.Fatal(err)
	}
	h := &Handler{uploadDir: uploadDir}
	e := echo.New()
	recorder := httptest.NewRecorder()
	ctx := e.NewContext(httptest.NewRequest(http.MethodGet, "/uploads/"+filename, nil), recorder)
	ctx.SetParamNames("filename")
	ctx.SetParamValues(filename)
	if err := h.ServeUpload(ctx); httpErrorStatus(err) != http.StatusNotFound {
		t.Fatalf("ServeUpload() error = %v, want 404 for symlink", err)
	}
}

func TestDecodePhotoMultipartRemovesMetadata(t *testing.T) {
	const secret = "GPS 52.2297 21.0122"
	photo := testJPEG(t)
	comment := append([]byte{0xFF, 0xFE, 0, byte(len(secret) + 2)}, secret...)
	dirty := append(append(append([]byte(nil), photo[:2]...), comment...), photo[2:]...)
	dirty = append(dirty, secret...)

	upload, err := decodePhotoMultipart(multipartRequest(t,
		multipartValue{name: "photo", filename: "photo.jpg", data: dirty},
		multipartValue{name: "updated_at", data: []byte("2026-12-14T12:34:56Z")},
	))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(upload.data, photo) {
		t.Fatal("stored photo must be the image without the added metadata")
	}
}
