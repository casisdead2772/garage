package claims

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type service struct {
	pool  *pgxpool.Pool
	store *store
}

func newService(pool *pgxpool.Pool) *service {
	return &service{pool: pool, store: newStore(pool)}
}

func (s *service) create(ctx context.Context, pointID, requesterID, verificationMethod, comment string) (Claim, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Claim{}, fmt.Errorf("begin claim creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	claimStatus, err := s.store.lockClaimPoint(ctx, tx, pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Claim{}, echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	}
	if err != nil {
		return Claim{}, fmt.Errorf("lock claim point: %w", err)
	}
	if claimStatus == "claimed" {
		return Claim{}, echo.NewHTTPError(http.StatusConflict, "Auto service point already has an owner")
	}

	hasMembership, err := s.store.hasActiveMembership(ctx, tx, pointID, requesterID)
	if err != nil {
		return Claim{}, fmt.Errorf("check claim membership: %w", err)
	}
	if hasMembership {
		return Claim{}, echo.NewHTTPError(http.StatusConflict, "You already manage this auto service point")
	}

	claimID, err := s.store.insertClaim(ctx, tx, pointID, requesterID, verificationMethod, strings.TrimSpace(comment))
	if isUniqueViolation(err) {
		return Claim{}, echo.NewHTTPError(http.StatusConflict, "A pending claim already exists")
	}
	if err != nil {
		return Claim{}, fmt.Errorf("create claim: %w", err)
	}
	if err := s.store.markPointClaimPending(ctx, tx, pointID); err != nil {
		return Claim{}, fmt.Errorf("mark point claim pending: %w", err)
	}
	if err := s.store.insertHistory(ctx, tx, claimID, requesterID, nil, "pending", "", 1); err != nil {
		return Claim{}, err
	}
	claim, err := s.store.loadClaim(ctx, tx, claimID)
	if err != nil {
		return Claim{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Claim{}, fmt.Errorf("commit claim creation: %w", err)
	}
	return claim, nil
}

func (s *service) list(ctx context.Context, status string, limit int) ([]Claim, int, error) {
	total, err := s.store.countClaims(ctx, status)
	if err != nil {
		return nil, 0, err
	}
	items, err := s.store.listClaims(ctx, status, limit)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *service) decide(ctx context.Context, claimID, reviewerID, decision string, version int, comment string) (Claim, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Claim{}, fmt.Errorf("begin claim decision: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	locked, err := s.store.lockClaimDecision(ctx, tx, claimID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Claim{}, echo.NewHTTPError(http.StatusNotFound, "Claim not found")
	}
	if err != nil {
		return Claim{}, fmt.Errorf("lock claim decision: %w", err)
	}
	if locked.status != "pending" || locked.version != version {
		return Claim{}, echo.NewHTTPError(http.StatusConflict, "Claim was already changed; refresh and try again")
	}
	pointClaimStatus, err := s.store.lockPointForClaimDecision(ctx, tx, locked.pointID)
	if err != nil {
		return Claim{}, fmt.Errorf("lock point for claim decision: %w", err)
	}
	if decision == "approved" && pointClaimStatus == "claimed" {
		return Claim{}, echo.NewHTTPError(http.StatusConflict, "Auto service point already has an owner")
	}

	comment = strings.TrimSpace(comment)
	if err := s.store.saveClaimDecision(ctx, tx, claimID, decision, comment, reviewerID); err != nil {
		return Claim{}, fmt.Errorf("save claim decision: %w", err)
	}
	if err := s.store.insertHistory(ctx, tx, claimID, reviewerID, &locked.status, decision, comment, locked.version+1); err != nil {
		return Claim{}, err
	}

	if decision == "approved" {
		if err := s.store.assignClaimOwner(ctx, tx, locked.pointID, locked.requesterID); err != nil {
			return Claim{}, fmt.Errorf("assign claim owner: %w", err)
		}
		if err := s.store.markPointClaimed(ctx, tx, locked.pointID); err != nil {
			return Claim{}, fmt.Errorf("mark point claimed: %w", err)
		}
	} else {
		if err := s.store.releaseRejectedClaimPoint(ctx, tx, locked.pointID); err != nil {
			return Claim{}, fmt.Errorf("release rejected claim point: %w", err)
		}
	}

	claim, err := s.store.loadClaim(ctx, tx, claimID)
	if err != nil {
		return Claim{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Claim{}, fmt.Errorf("commit claim decision: %w", err)
	}
	return claim, nil
}
