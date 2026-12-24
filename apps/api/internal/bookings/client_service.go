package bookings

import "context"

func (s *service) ListMyBookings(ctx context.Context, clientID string) ([]Booking, error) {
	return listClientBookings(ctx, s.pool, clientID)
}

func (s *service) ListMyRequests(ctx context.Context, clientID string) ([]BookingRequest, error) {
	return listClientBookingRequests(ctx, s.pool, clientID)
}
