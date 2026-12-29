package serviceprofile

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/imagemeta"
)

const (
	maxPhotoSize         int64 = 5 << 20
	maxUpdatedAtSize           = 1024
	maxMultipartOverhead int64 = 1 << 20
)

var generatedUploadNamePattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\.(jpg|png|webp)$`)

type photoUpload struct {
	data      []byte
	extension string
	updatedAt time.Time
}

func (h *Handler) UploadPointPhoto(c echo.Context) error {
	return h.uploadPointPhoto(c, false)
}

func (h *Handler) AdminUploadPointPhoto(c echo.Context) error {
	return h.uploadPointPhoto(c, true)
}

func (h *Handler) uploadPointPhoto(c echo.Context, admin bool) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	req := c.Request()
	req.Body = http.MaxBytesReader(c.Response(), req.Body, maxPhotoSize+maxMultipartOverhead)
	upload, err := decodePhotoMultipart(req)
	if err != nil {
		return err
	}

	var userID string
	if !admin {
		principal := auth.PrincipalFromContext(c)
		userID = principal.UserID
	}
	point, err := h.service().UpdatePointPhoto(req.Context(), pointID, userID, admin, upload)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, point)
}

func decodePhotoMultipart(req *http.Request) (photoUpload, error) {
	reader, err := req.MultipartReader()
	if err != nil {
		return photoUpload{}, echo.NewHTTPError(http.StatusBadRequest, "multipart/form-data with photo and updated_at is required")
	}

	var upload photoUpload
	var rawUpdatedAt string
	photoSeen, updatedAtSeen := false, false
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return photoUpload{}, multipartReadError(err)
		}
		name := part.FormName()
		if name != "photo" && name != "updated_at" {
			_ = part.Close()
			return photoUpload{}, echo.NewHTTPError(http.StatusBadRequest, "Only photo and updated_at multipart fields are allowed")
		}

		switch name {
		case "photo":
			if photoSeen || part.FileName() == "" {
				_ = part.Close()
				return photoUpload{}, echo.NewHTTPError(http.StatusBadRequest, "Exactly one photo file is required")
			}
			photoSeen = true
			upload.data, err = io.ReadAll(io.LimitReader(part, maxPhotoSize+1))
			if err != nil {
				_ = part.Close()
				return photoUpload{}, multipartReadError(err)
			}
			if int64(len(upload.data)) > maxPhotoSize {
				_ = part.Close()
				return photoUpload{}, echo.NewHTTPError(http.StatusRequestEntityTooLarge, "Photo must not exceed 5 MiB")
			}
		case "updated_at":
			if updatedAtSeen || part.FileName() != "" {
				_ = part.Close()
				return photoUpload{}, echo.NewHTTPError(http.StatusBadRequest, "Exactly one updated_at form value is required")
			}
			updatedAtSeen = true
			raw, readErr := io.ReadAll(io.LimitReader(part, maxUpdatedAtSize+1))
			if readErr != nil {
				_ = part.Close()
				return photoUpload{}, multipartReadError(readErr)
			}
			if len(raw) > maxUpdatedAtSize {
				_ = part.Close()
				return photoUpload{}, echo.NewHTTPError(http.StatusBadRequest, "updated_at is too long")
			}
			rawUpdatedAt = string(raw)
		}
		if err := part.Close(); err != nil {
			return photoUpload{}, multipartReadError(err)
		}
	}
	if !photoSeen || !updatedAtSeen {
		return photoUpload{}, echo.NewHTTPError(http.StatusBadRequest, "Both photo and updated_at are required")
	}
	upload.updatedAt, err = parseExpectedUpdatedAt(rawUpdatedAt)
	if err != nil {
		return photoUpload{}, err
	}
	upload.extension, err = detectPhotoFormat(upload.data)
	if err != nil {
		return photoUpload{}, err
	}
	// Photos are public: a phone photo would reveal where it was taken.
	upload.data, err = imagemeta.Strip(upload.extension, upload.data)
	if err != nil {
		return photoUpload{}, echo.NewHTTPError(http.StatusBadRequest, "Photo content must be a complete JPEG, PNG or WebP image")
	}
	return upload, nil
}

func multipartReadError(err error) error {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "Multipart request is too large; photo must not exceed 5 MiB")
	}
	return echo.NewHTTPError(http.StatusBadRequest, "Malformed multipart request")
}

func detectPhotoFormat(data []byte) (string, error) {
	switch http.DetectContentType(data) {
	case "image/jpeg":
		if _, err := jpeg.DecodeConfig(bytes.NewReader(data)); err == nil {
			return "jpg", nil
		}
	case "image/png":
		if _, err := png.DecodeConfig(bytes.NewReader(data)); err == nil {
			return "png", nil
		}
	}
	if isWebP(data) {
		return "webp", nil
	}
	return "", echo.NewHTTPError(http.StatusBadRequest, "Photo content must be a valid JPEG, PNG or WebP image")
}

func isWebP(data []byte) bool {
	if len(data) < 20 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return false
	}
	if uint64(binary.LittleEndian.Uint32(data[4:8]))+8 != uint64(len(data)) {
		return false
	}
	chunk := string(data[12:16])
	if chunk != "VP8 " && chunk != "VP8L" && chunk != "VP8X" {
		return false
	}
	chunkSize := uint64(binary.LittleEndian.Uint32(data[16:20]))
	return chunkSize > 0 && chunkSize+20 <= uint64(len(data))
}

func generateUploadName(extension string) (string, error) {
	var id [16]byte
	if _, err := io.ReadFull(rand.Reader, id[:]); err != nil {
		return "", err
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(id[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32] + "." + extension, nil
}

func writeUploadFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		_ = file.Close()
		if !ok {
			_ = os.Remove(path)
		}
	}()
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	ok = true
	return nil
}

func managedUploadPath(uploadDir, imageURL string) (string, bool) {
	const prefix = "/uploads/"
	if len(imageURL) <= len(prefix) || imageURL[:len(prefix)] != prefix {
		return "", false
	}
	filename := imageURL[len(prefix):]
	if !generatedUploadNamePattern.MatchString(filename) || filepath.Base(filename) != filename {
		return "", false
	}
	return filepath.Join(uploadDir, filename), true
}

func (h *Handler) ServeUpload(c echo.Context) error {
	filename := c.Param("filename")
	if !generatedUploadNamePattern.MatchString(filename) {
		return echo.NewHTTPError(http.StatusNotFound, "Upload not found")
	}
	path, ok := managedUploadPath(h.uploadDir, "/uploads/"+filename)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "Upload not found")
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return echo.NewHTTPError(http.StatusNotFound, "Upload not found")
	}
	if err != nil {
		return fmt.Errorf("stat upload path: %w", err)
	}
	if !info.Mode().IsRegular() {
		return echo.NewHTTPError(http.StatusNotFound, "Upload not found")
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return echo.NewHTTPError(http.StatusNotFound, "Upload not found")
	}
	if err != nil {
		return fmt.Errorf("open upload: %w", err)
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil {
		return fmt.Errorf("stat upload: %w", err)
	}
	if !info.Mode().IsRegular() {
		return echo.NewHTTPError(http.StatusNotFound, "Upload not found")
	}

	contentTypes := map[string]string{"jpg": "image/jpeg", "png": "image/png", "webp": "image/webp"}
	c.Response().Header().Set(echo.HeaderContentType, contentTypes[filepath.Ext(filename)[1:]])
	c.Response().Header().Set("X-Content-Type-Options", "nosniff")
	c.Response().Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	c.Response().Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(c.Response(), c.Request(), filename, info.ModTime(), file)
	return nil
}
