package bookings

import "github.com/jackc/pgx/v5/pgxpool"

type service struct {
	pool     *pgxpool.Pool
	currency string
}

func newService(pool *pgxpool.Pool, currency string) *service {
	return &service{pool: pool, currency: currency}
}
