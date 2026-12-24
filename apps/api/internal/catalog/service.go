package catalog

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const queryTimeout = 5 * time.Second

var errAutoServicePointNotFound = errors.New("auto service point not found")

type Service struct {
	store *Store
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func (s *Service) Get(ctx context.Context, id string) (AutoServicePoint, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	point, err := s.store.get(ctx, id)
	if errors.Is(err, errAutoServicePointNotFound) {
		return AutoServicePoint{}, err
	}
	if err != nil {
		return AutoServicePoint{}, fmt.Errorf("get auto service point: %w", err)
	}
	return point, nil
}

func (s *Service) ListSpecializationTags(ctx context.Context) ([]ServiceTag, error) {
	return s.listPublicTags(ctx, "specialization")
}

func (s *Service) ListVehicleMakes(ctx context.Context) ([]ServiceTag, error) {
	return s.listPublicTags(ctx, "vehicle_make")
}

func (s *Service) listPublicTags(ctx context.Context, kind string) ([]ServiceTag, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return s.store.listPublicTags(ctx, kind)
}
