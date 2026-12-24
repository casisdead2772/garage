package serviceprofile

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/members"
)

func (s *Service) ListPoints(ctx context.Context, userID string) ([]Point, error) {
	// Opening the cabinet accepts invitations sent to the person's number.
	if err := members.ActivateInvitations(ctx, s.pool, userID); err != nil {
		return nil, err
	}
	return s.store.ListPoints(ctx, s.pool, userID)
}

func (s *Service) GetPoint(ctx context.Context, userID, pointID string) (Point, error) {
	return s.store.LoadPoint(ctx, s.pool, userID, pointID)
}

func (s *Service) UpdatePoint(
	ctx context.Context,
	userID, pointID string,
	input updatePointInput,
	resolvedHours resolvedOpeningHours,
	expectedUpdatedAt time.Time,
) (Point, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Point{}, fmt.Errorf("begin service profile update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := s.store.LockManagedPoint(ctx, tx, pointID, userID, &expectedUpdatedAt); err != nil {
		return Point{}, err
	}
	if err := s.store.ReplaceOpeningHoursRules(ctx, tx, pointID, resolvedHours); err != nil {
		return Point{}, err
	}
	if err := s.store.UpdateManagedPoint(ctx, tx, pointID, userID, input, resolvedHours); err != nil {
		return Point{}, fmt.Errorf("update service profile: %w", err)
	}
	point, err := s.store.LoadPoint(ctx, tx, userID, pointID)
	if err != nil {
		return Point{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Point{}, fmt.Errorf("commit service profile update: %w", err)
	}
	return point, nil
}

func (s *Service) AdminUpdatePoint(
	ctx context.Context,
	pointID string,
	input adminUpdatePointInput,
	resolvedHours resolvedOpeningHours,
	expectedUpdatedAt time.Time,
) (Point, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Point{}, fmt.Errorf("begin admin service point update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	currentUpdatedAt, err := s.store.LockAdminPoint(ctx, tx, pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Point{}, echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return Point{}, fmt.Errorf("lock admin service point: %w", err)
	}
	if !currentUpdatedAt.Equal(expectedUpdatedAt) {
		return Point{}, echo.NewHTTPError(http.StatusConflict, "Auto service point was changed; refresh and try again")
	}
	if err := s.store.ReplaceOpeningHoursRules(ctx, tx, pointID, resolvedHours); err != nil {
		return Point{}, err
	}
	if err := s.store.UpdateAdminPoint(ctx, tx, pointID, input, resolvedHours); err != nil {
		return Point{}, err
	}
	if input.TimeZone.Set {
		if err := bookings.RebuildSchedule(ctx, tx, pointID, true); err != nil {
			return Point{}, err
		}
	}
	point, err := s.store.LoadAdminPoint(ctx, tx, pointID)
	if err != nil {
		return Point{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Point{}, fmt.Errorf("commit admin service point update: %w", err)
	}
	return point, nil
}

func (s *Service) AdminCreatePoint(
	ctx context.Context,
	input adminCreatePointInput,
	resolvedHours resolvedOpeningHours,
) (Point, error) {
	phone := normalizeOptionalText(&input.Phone)
	website := normalizeOptionalText(&input.Website)
	description := normalizeOptionalText(&input.Description)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Point{}, fmt.Errorf("begin admin service point creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	pointID, err := s.store.CreateAdminPoint(ctx, tx, input, resolvedHours, phone, website, description)
	if err != nil {
		return Point{}, err
	}
	if err := s.store.CreatePointSource(ctx, tx, pointID, "admin_manual", "Создано администратором Pasat"); err != nil {
		return Point{}, fmt.Errorf("create admin service point source: %w", err)
	}
	if resolvedHours.ReplaceRules {
		if err := s.store.ReplaceOpeningHoursRules(ctx, tx, pointID, resolvedHours); err != nil {
			return Point{}, err
		}
	}
	point, err := s.store.LoadAdminPoint(ctx, tx, pointID)
	if err != nil {
		return Point{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Point{}, fmt.Errorf("commit admin service point creation: %w", err)
	}
	return point, nil
}
