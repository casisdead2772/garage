package appeals

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/imagemeta"
)

const (
	maxDocuments          = 5
	maxDocumentSize       = 10 << 20
	maxAppealRequest      = maxDocuments*maxDocumentSize + 1<<20
	maxAppealField        = 16 << 10
	maxDocumentNameLength = 120
)

var storageKeyPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type upload struct {
	name        string
	contentType string
	data        []byte
}

type appealForm struct {
	fields    map[string]string
	documents []upload
}

// readAppealForm streams the multipart body, so that an oversized file is
// refused before it is read completely and nothing reaches the disk.
func readAppealForm(c echo.Context) (appealForm, error) {
	req := c.Request()
	req.Body = http.MaxBytesReader(c.Response(), req.Body, maxAppealRequest)
	reader, err := req.MultipartReader()
	if err != nil {
		return appealForm{}, echo.NewHTTPError(http.StatusBadRequest, "multipart/form-data is required")
	}
	form := appealForm{fields: map[string]string{}}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return form, nil
		}
		if err != nil {
			return appealForm{}, bodyError(err)
		}
		if err := form.add(part); err != nil {
			return appealForm{}, err
		}
	}
}

func (form *appealForm) add(part *multipart.Part) error {
	defer func() { _ = part.Close() }()
	name := part.FormName()
	switch name {
	case "documents":
		if part.FileName() == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "Documents must be files")
		}
		if len(form.documents) == maxDocuments {
			return echo.NewHTTPError(http.StatusBadRequest, "At most 5 documents are allowed")
		}
		data, err := io.ReadAll(io.LimitReader(part, maxDocumentSize+1))
		if err != nil {
			return bodyError(err)
		}
		if len(data) > maxDocumentSize {
			return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "A document must not exceed 10 MiB")
		}
		contentType, err := detectDocumentType(data)
		if err != nil {
			return err
		}
		if data, err = withoutMetadata(contentType, data); err != nil {
			return err
		}
		form.documents = append(form.documents, upload{
			name: safeFilename(part.FileName(), contentType), contentType: contentType, data: data,
		})
	case "point_id", "position", "comment":
		if _, seen := form.fields[name]; seen || part.FileName() != "" {
			return echo.NewHTTPError(http.StatusBadRequest, "Each text field must be sent once")
		}
		data, err := io.ReadAll(io.LimitReader(part, maxAppealField+1))
		if err != nil {
			return bodyError(err)
		}
		if len(data) > maxAppealField {
			return echo.NewHTTPError(http.StatusBadRequest, "A text field is too long")
		}
		form.fields[name] = strings.TrimSpace(strings.ToValidUTF8(string(data), ""))
	default:
		return echo.NewHTTPError(http.StatusBadRequest, "Unknown form field")
	}
	return nil
}

func bodyError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "Documents are too large")
	}
	return echo.NewHTTPError(http.StatusBadRequest, "Malformed multipart request")
}

// detectDocumentType trusts only the content, never the name or declared type.
func detectDocumentType(data []byte) (string, error) {
	switch http.DetectContentType(data) {
	case "image/jpeg":
		if _, err := jpeg.DecodeConfig(bytes.NewReader(data)); err == nil {
			return "image/jpeg", nil
		}
	case "image/png":
		if _, err := png.DecodeConfig(bytes.NewReader(data)); err == nil {
			return "image/png", nil
		}
	case "application/pdf":
		if tail := data[max(0, len(data)-2048):]; bytes.Contains(tail, []byte("%%EOF")) {
			return "application/pdf", nil
		}
	}
	return "", echo.NewHTTPError(http.StatusBadRequest, "Documents must be valid PDF, JPEG or PNG files")
}

// withoutMetadata removes the place and device from photos; PDF stays as sent.
func withoutMetadata(contentType string, data []byte) ([]byte, error) {
	format := map[string]string{"image/jpeg": "jpg", "image/png": "png"}[contentType]
	if format == "" {
		return data, nil
	}
	clean, err := imagemeta.Strip(format, data)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "Documents must be valid PDF, JPEG or PNG files")
	}
	return clean, nil
}

// safeFilename is used only for display and download; the extension follows
// the detected type.
func safeFilename(raw, contentType string) string {
	name := filepath.Base(strings.ReplaceAll(strings.ToValidUTF8(raw, ""), `\`, "/"))
	name = strings.TrimSuffix(name, filepath.Ext(name))
	name = strings.Map(func(char rune) rune {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || strings.ContainsRune(" -_.()", char) {
			return char
		}
		return -1
	}, name)
	name = strings.Trim(name, " .")
	if runes := []rune(name); len(runes) > maxDocumentNameLength {
		name = string(runes[:maxDocumentNameLength])
	}
	if name == "" {
		name = "document"
	}
	return name + map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "application/pdf": ".pdf"}[contentType]
}

// documentStorage keeps files in a directory that no public route serves.
type documentStorage struct {
	dir string
}

func (s documentStorage) path(key string) (string, error) {
	if !storageKeyPattern.MatchString(key) {
		return "", fmt.Errorf("invalid document storage key")
	}
	return filepath.Join(s.dir, key), nil
}

func (s documentStorage) save(data []byte) (string, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return "", fmt.Errorf("create private directory: %w", err)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate document key: %w", err)
	}
	key := hex.EncodeToString(raw)
	path, err := s.path(key)
	if err != nil {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("create document: %w", err)
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("write document: %w", err)
	}
	return key, nil
}

func (s documentStorage) read(key string) ([]byte, error) {
	path, err := s.path(key)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (s documentStorage) remove(keys []string) error {
	var failures []error
	for _, key := range keys {
		path, err := s.path(key)
		if err == nil {
			err = os.Remove(path)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func checksum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}
