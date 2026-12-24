package bookings

import (
	"context"
	"time"
)

func (s *service) ListSlots(ctx context.Context, pointID string, from time.Time, to *time.Time, limit int) (SlotsResponse, error) {
	response := SlotsResponse{Items: make([]Slot, 0), Services: make([]Service, 0)}
	timeZone, err := s.initializeLocalPoint(ctx, pointID)
	if err != nil {
		return SlotsResponse{}, err
	}
	response.TimeZone = timeZone

	response.Services, err = listBookingServices(ctx, s.pool, pointID)
	if err != nil {
		return SlotsResponse{}, err
	}
	var toValue any
	if to != nil {
		toValue = *to
	}
	response.Items, err = listAvailableSlots(ctx, s.pool, pointID, from, toValue, limit)
	if err != nil {
		return SlotsResponse{}, err
	}
	return response, nil
}
