package serviceprofile

import "github.com/jackc/pgx/v5/pgxpool"

// Service coordinates service-profile application scenarios. PostgreSQL access
// stays in Store, while transaction boundaries belong to this service.
type Service struct {
	pool      *pgxpool.Pool
	store     *Store
	uploadDir string
}

func NewService(pool *pgxpool.Pool, uploadDir string) *Service {
	return &Service{pool: pool, store: NewStore(), uploadDir: uploadDir}
}
