package serviceprofile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

func (s *Service) ListActiveRequestableTags(ctx context.Context, kind string) ([]TagSummary, error) {
	return s.store.ListActiveRequestableTags(ctx, s.pool, kind)
}

func (s *Service) ListPointTags(ctx context.Context, pointID, userID string) ([]PointTag, error) {
	if err := s.store.RequireActiveMembership(ctx, s.pool, pointID, userID); err != nil {
		return nil, err
	}
	return s.store.ListPointTags(ctx, s.pool, pointID)
}

func (s *Service) RequestTag(
	ctx context.Context,
	pointID, userID string,
	input tagRequestInput,
) (PointTag, bool, error) {
	evidence, err := json.Marshal(input.Evidence)
	if err != nil {
		return PointTag{}, false, fmt.Errorf("encode tag evidence: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PointTag{}, false, fmt.Errorf("begin specialization tag request: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := s.store.LockManagedPoint(ctx, tx, pointID, userID, nil); err != nil {
		return PointTag{}, false, err
	}
	if err := s.store.LockActiveRequestableTag(ctx, tx, input.TagID); err != nil {
		return PointTag{}, false, err
	}

	status, err := s.store.LockPointTagRequest(ctx, tx, pointID, input.TagID)
	created := false
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if err := s.store.CreatePointTagRequest(ctx, tx, pointID, input.TagID, userID, evidence); err != nil {
			return PointTag{}, false, fmt.Errorf("create specialization tag request: %w", err)
		}
		created = true
	case err != nil:
		return PointTag{}, false, fmt.Errorf("lock specialization tag request: %w", err)
	case status == "verified":
		return PointTag{}, false, echo.NewHTTPError(http.StatusConflict, "Specialization tag is already verified")
	case status == "pending":
		// The point/tag pair is the natural idempotency key. Repeated pending
		// submissions deliberately preserve the original evidence.
	case status == "rejected":
		if err := s.store.ResubmitPointTagRequest(ctx, tx, pointID, input.TagID, userID, evidence); err != nil {
			return PointTag{}, false, fmt.Errorf("resubmit specialization tag request: %w", err)
		}
	default:
		return PointTag{}, false, fmt.Errorf("unknown specialization tag request status")
	}

	item, err := s.store.LoadPointTag(ctx, tx, pointID, input.TagID)
	if err != nil {
		return PointTag{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PointTag{}, false, fmt.Errorf("commit specialization tag request: %w", err)
	}
	return item, created, nil
}

func (s *Service) ListTagRequests(ctx context.Context, status string, limit int) ([]AdminTagRequest, int, error) {
	return s.store.ListTagRequests(ctx, s.pool, status, limit)
}

func (s *Service) DecideTagRequest(
	ctx context.Context,
	pointID, tagID, userID, decision, rejectionReason string,
) (AdminTagRequest, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AdminTagRequest{}, fmt.Errorf("begin tag request decision: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	pointActive, err := s.store.LockPointForTagDecision(ctx, tx, pointID)
	if err != nil {
		return AdminTagRequest{}, err
	}
	tagActive, tagKind, err := s.store.LockTagForDecision(ctx, tx, tagID)
	if err != nil {
		return AdminTagRequest{}, err
	}
	currentStatus, err := s.store.LockTagRequestDecision(ctx, tx, pointID, tagID)
	if err != nil {
		return AdminTagRequest{}, err
	}
	if currentStatus != "pending" {
		return AdminTagRequest{}, echo.NewHTTPError(http.StatusConflict, "Tag request was already decided")
	}
	if decision == "verified" && (!pointActive || !tagActive || (tagKind != "specialization" && tagKind != "vehicle_make")) {
		return AdminTagRequest{}, echo.NewHTTPError(http.StatusConflict, "An active point and active specialization or vehicle make tag are required for approval")
	}
	if err := s.store.SaveTagRequestDecision(ctx, tx, pointID, tagID, userID, decision, rejectionReason); err != nil {
		return AdminTagRequest{}, fmt.Errorf("save tag request decision: %w", err)
	}
	item, err := s.store.LoadAdminTagRequest(ctx, tx, pointID, tagID)
	if err != nil {
		return AdminTagRequest{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AdminTagRequest{}, fmt.Errorf("commit tag request decision: %w", err)
	}
	return item, nil
}
