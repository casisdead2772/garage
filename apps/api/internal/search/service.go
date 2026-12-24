package search

import (
	"context"
	"errors"
	"time"
)

const queryTimeout = 5 * time.Second

var errInvalidCursor = errors.New("cursor is invalid or does not match the filters")

type Store interface {
	Search(ctx context.Context, query Query) (Page, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) List(ctx context.Context, query Query) (Page, error) {
	filterHash, err := query.filterHash()
	if err != nil {
		return Page{}, err
	}
	cursor, err := decodeCursor(query.RawCursor, filterHash)
	if err != nil {
		return Page{}, errInvalidCursor
	}
	query.Cursor = cursor
	query.FilterHash = filterHash

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return s.store.Search(ctx, query)
}
