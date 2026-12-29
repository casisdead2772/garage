package serviceoffers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type Service struct {
	pool  *pgxpool.Pool
	store *Store
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, store: NewStore()}
}

func (s *Service) ListOffers(ctx context.Context, userID, pointID string) ([]Offer, error) {
	if _, err := memberRole(ctx, s.pool, userID, pointID, false); err != nil {
		return nil, err
	}
	return s.store.ListOffers(ctx, s.pool, pointID)
}

// lockPoint checks who may change the price list and locks the point.
type lockPoint func(ctx context.Context, tx pgx.Tx) error

func (s *Service) asMember(userID, pointID string) lockPoint {
	return func(ctx context.Context, tx pgx.Tx) error { return s.store.LockManagedPoint(ctx, tx, userID, pointID) }
}

func (s *Service) CreateOffer(ctx context.Context, userID, pointID string, input OfferInput) (Offer, error) {
	return s.createOffer(ctx, s.asMember(userID, pointID), userID, pointID, input)
}

func (s *Service) createOffer(ctx context.Context, lock lockPoint, userID, pointID string, input OfferInput) (Offer, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Offer{}, fmt.Errorf("begin service offer creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lock(ctx, tx); err != nil {
		return Offer{}, err
	}
	if err := s.store.LockActiveWork(ctx, tx, input.WorkID); err != nil {
		return Offer{}, err
	}
	offer, err := s.store.CreateOffer(ctx, tx, pointID, input, newPriceMetadata(userID, input))
	if err != nil {
		return Offer{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Offer{}, fmt.Errorf("commit service offer creation: %w", err)
	}
	return offer, nil
}

func (s *Service) ReplaceOffer(
	ctx context.Context,
	userID, pointID, offerID string,
	input OfferInput,
	expectedUpdatedAt time.Time,
) (Offer, error) {
	return s.replaceOffer(ctx, s.asMember(userID, pointID), userID, pointID, offerID, input, expectedUpdatedAt)
}

func (s *Service) replaceOffer(
	ctx context.Context,
	lock lockPoint,
	userID, pointID, offerID string,
	input OfferInput,
	expectedUpdatedAt time.Time,
) (Offer, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Offer{}, fmt.Errorf("begin service offer replacement: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lock(ctx, tx); err != nil {
		return Offer{}, err
	}
	current, err := s.store.LockOffer(ctx, tx, pointID, offerID)
	if err != nil {
		return Offer{}, err
	}
	if !current.UpdatedAt.Equal(expectedUpdatedAt) {
		return Offer{}, echo.NewHTTPError(http.StatusConflict, "Service offer was changed; refresh and try again")
	}

	if err := s.store.LockActiveWork(ctx, tx, input.WorkID); err != nil {
		return Offer{}, err
	}
	metadata := replacementPriceMetadata(userID, input, current)
	offer, err := s.store.ReplaceOffer(ctx, tx, pointID, offerID, input, metadata)
	if err != nil {
		return Offer{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Offer{}, fmt.Errorf("commit service offer replacement: %w", err)
	}
	return offer, nil
}

func replacementPriceMetadata(userID string, input OfferInput, current Offer) priceMetadata {
	if !input.hasSamePrice(current) {
		return newPriceMetadata(userID, input)
	}
	return priceMetadata{
		updatedAt: current.PriceUpdatedAt, updatedBy: current.PriceUpdatedBy,
		sourceType: current.PriceSourceType, sourceURL: current.PriceSourceURL,
		retrievedAt: current.PriceSourceRetrievedAt, attribution: current.PriceSourceAttribution,
		sha256: current.PriceSourceSHA256,
	}
}

func newPriceMetadata(userID string, input OfferInput) priceMetadata {
	metadata := priceMetadata{sourceType: "owner"}
	if input.PriceKind != "unknown" {
		now := time.Now()
		metadata.updatedAt, metadata.updatedBy = &now, &userID
	}
	return metadata
}
