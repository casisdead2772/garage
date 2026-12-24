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
	documents documentService
	files     fileService
	deletion  deletionService
	shares    shareService
	currency  string
	location  *time.Location
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// NewHandler stores attachments in privateDir, which must not be served publicly.
func NewHandler(pool *pgxpool.Pool, currency string, location *time.Location, privateDir string) *Handler {
	return &Handler{
		vehicles:  vehicleService{pool: pool, currency: currency, location: location},
		entries:   entryService{pool: pool, currency: currency, location: location},
		fuel:      fuelService{pool: pool, currency: currency, location: location},
		reminders: reminderService{pool: pool, currency: currency, location: location},
		documents: documentService{pool: pool},
		files:     fileService{pool: pool, store: FileStore(privateDir)},
		deletion:  deletionService{pool: pool},
		shares:    shareService{pool: pool, currency: currency},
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
	e.POST("/api/v1/garage/vehicles/:id/reminders/batch", h.CreateReminders, requireAuth)
	e.PATCH("/api/v1/garage/reminders/:id", h.UpdateReminder, requireAuth)
	e.POST("/api/v1/garage/vehicles/:id/odometer", h.UpdateOdometer, requireAuth)
	e.POST("/api/v1/garage/vehicles/:id/documents", h.CreateDocument, requireAuth)
	e.PATCH("/api/v1/garage/documents/:id", h.UpdateDocument, requireAuth)

	e.POST("/api/v1/garage/entries/:id/files", h.UploadFile(EntryFile), requireAuth)
	e.POST("/api/v1/garage/fuel-entries/:id/files", h.UploadFile(FuelFile), requireAuth)
	e.POST("/api/v1/garage/documents/:id/files", h.UploadFile(DocumentFile), requireAuth)
	e.GET("/api/v1/garage/files/:id", h.DownloadFile, requireAuth)

	e.GET("/api/v1/garage/deleted", h.ListDeleted, requireAuth)
	for path, item := range map[string]deletable{
		"vehicles": deletableVehicle, "entries": deletableEntry, "fuel-entries": deletableFuel,
		"reminders": deletableReminder, "documents": deletableDocument, "files": deletableFile,
	} {
		e.DELETE("/api/v1/garage/"+path+"/:id", h.Delete(item), requireAuth)
		e.POST("/api/v1/garage/"+path+"/:id/restore", h.Restore(item), requireAuth)
	}

	e.GET("/api/v1/garage/vehicles/:id/shares", h.ListShares, requireAuth)
	e.POST("/api/v1/garage/vehicles/:id/shares", h.CreateShare, requireAuth)
	e.DELETE("/api/v1/garage/shares/:id", h.RevokeShare, requireAuth)
	// The only public route here: the token is the permission.
	e.GET("/api/v1/garage/shared-history", h.GetSharedHistory)
}
