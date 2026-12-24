package garage

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	vehicles  vehicleService
	entries   entryService
	fuel      fuelService
	reminders reminderService
	currency  string
	location  *time.Location
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func NewHandler(pool *pgxpool.Pool, currency string, location *time.Location) *Handler {
	return &Handler{
		vehicles:  vehicleService{pool: pool, currency: currency, location: location},
		entries:   entryService{pool: pool, currency: currency, location: location},
		fuel:      fuelService{pool: pool, currency: currency, location: location},
		reminders: reminderService{pool: pool, currency: currency, location: location},
		currency:  currency,
		location:  location,
	}
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.GET("/api/v1/garage/vehicles", h.List, requireAuth)
	e.POST("/api/v1/garage/vehicles", h.CreateVehicle, requireAuth)
	e.GET("/api/v1/garage/vehicles/:id", h.GetVehicle, requireAuth)
	e.PATCH("/api/v1/garage/vehicles/:id", h.UpdateVehicle, requireAuth)
	e.POST("/api/v1/garage/vehicles/:id/entries", h.CreateEntry, requireAuth)
	e.PATCH("/api/v1/garage/entries/:id", h.UpdateEntry, requireAuth)
	e.POST("/api/v1/garage/vehicles/:id/fuel-entries", h.CreateFuelEntry, requireAuth)
	e.PATCH("/api/v1/garage/fuel-entries/:id", h.UpdateFuelEntry, requireAuth)
	e.POST("/api/v1/garage/vehicles/:id/reminders", h.CreateReminder, requireAuth)
	e.PATCH("/api/v1/garage/reminders/:id", h.UpdateReminder, requireAuth)
}
