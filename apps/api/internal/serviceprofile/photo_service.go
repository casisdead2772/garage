package serviceprofile

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
)

func (s *Service) UpdatePointPhoto(
	ctx context.Context,
	pointID, userID string,
	admin bool,
	upload photoUpload,
) (Point, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Point{}, fmt.Errorf("begin service point photo update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldImageURL *string
	if admin {
		currentUpdatedAt, currentImageURL, err := s.store.LockAdminPointPhoto(ctx, tx, pointID)
		if err != nil {
			return Point{}, err
		}
		oldImageURL = currentImageURL
		if !currentUpdatedAt.Equal(upload.updatedAt) {
			return Point{}, echo.NewHTTPError(http.StatusConflict, "Auto service point was changed; refresh and try again")
		}
	} else {
		if err := s.store.LockManagedPoint(ctx, tx, pointID, userID, &upload.updatedAt); err != nil {
			return Point{}, err
		}
		oldImageURL, err = s.store.LoadPointPhoto(ctx, tx, pointID)
		if err != nil {
			return Point{}, err
		}
	}

	filename, err := generateUploadName(upload.extension)
	if err != nil {
		return Point{}, fmt.Errorf("generate upload filename: %w", err)
	}
	if err := os.MkdirAll(s.uploadDir, 0o750); err != nil {
		return Point{}, fmt.Errorf("create upload directory: %w", err)
	}
	newPath := filepath.Join(s.uploadDir, filename)
	if err := writeUploadFile(newPath, upload.data); err != nil {
		return Point{}, fmt.Errorf("store service point photo: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(newPath)
		}
	}()

	imageURL := "/uploads/" + filename
	if err := s.store.UpdatePointPhoto(ctx, tx, pointID, imageURL); err != nil {
		return Point{}, fmt.Errorf("update service point photo: %w", err)
	}
	var point Point
	if admin {
		point, err = s.store.LoadAdminPoint(ctx, tx, pointID)
	} else {
		point, err = s.store.LoadPoint(ctx, tx, userID, pointID)
	}
	if err != nil {
		return Point{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Point{}, fmt.Errorf("commit service point photo update: %w", err)
	}
	committed = true

	// The database and new file are already committed. Old generated files are
	// removed best-effort; an external or otherwise unsafe URL is never touched.
	if oldImageURL != nil {
		if oldPath, ok := managedUploadPath(s.uploadDir, *oldImageURL); ok && oldPath != newPath {
			_ = os.Remove(oldPath)
		}
	}
	return point, nil
}
