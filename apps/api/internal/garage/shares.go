package garage

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

const (
	// ShareTokenHeader carries the token, so that it never gets into request logs.
	ShareTokenHeader = "Garage-Share-Token"
	shareTokenBytes  = 32
	maxShareDays     = 365
	maxActiveShares  = 20
)

type shareService struct {
	pool     *pgxpool.Pool
	currency string
}

// SharedFields are hidden from the buyer unless the driver turns each on.
type SharedFields struct {
	Plate  bool `json:"show_plate"`
	VIN    bool `json:"show_vin"`
	Prices bool `json:"show_prices"`
	Notes  bool `json:"show_notes"`
}

type HistoryShare struct {
	ID string `json:"id"`
	SharedFields
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	// Token is returned once, when the link is created.
	Token string `json:"token,omitempty"`
}

type shareInput struct {
	SharedFields
	ExpiresInDays int `json:"expires_in_days"`
}

// SharedHistory is what a stranger with the link gets. Hidden fields are nil
// and absent from the JSON; Show tells them apart from the ones left empty.
type SharedHistory struct {
	Make         string        `json:"make"`
	Model        string        `json:"model"`
	ModelYear    *int          `json:"model_year"`
	OdometerKm   *int          `json:"odometer_km"`
	Currency     string        `json:"currency"`
	Show         SharedFields  `json:"show"`
	ExpiresAt    time.Time     `json:"expires_at"`
	LicensePlate *string       `json:"license_plate,omitempty"`
	VIN          *string       `json:"vin,omitempty"`
	Entries      []SharedEntry `json:"entries"`
}

type SharedEntry struct {
	Title       string  `json:"title"`
	PerformedOn string  `json:"performed_on"`
	OdometerKm  *int    `json:"odometer_km"`
	CostMinor   *int64  `json:"cost_minor,omitempty"`
	Notes       *string `json:"notes,omitempty"`
	// ServiceConfirmed: the record came from a report of the service and was not changed.
	ServiceConfirmed bool `json:"service_confirmed"`
}

func (h *Handler) CreateShare(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	var input shareInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if input.ExpiresInDays < 1 || input.ExpiresInDays > maxShareDays {
		return echo.NewHTTPError(http.StatusBadRequest, "The link must expire in 1 to 365 days")
	}
	share, err := h.shares.create(c.Request().Context(), auth.PrincipalFromContext(c).UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	return c.JSON(http.StatusCreated, share)
}

func (h *Handler) ListShares(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	shares, err := h.shares.list(c.Request().Context(), auth.PrincipalFromContext(c).UserID, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": shares})
}

func (h *Handler) RevokeShare(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid share id")
	}
	if err := h.shares.revoke(c.Request().Context(), auth.PrincipalFromContext(c).UserID, c.Param("id")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) GetSharedHistory(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	history, err := h.shares.open(c.Request().Context(), c.Request().Header.Get(ShareTokenHeader))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, history)
}

func hashShareToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s shareService) create(ctx context.Context, userID, vehicleID string, input shareInput) (HistoryShare, error) {
	raw := make([]byte, shareTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return HistoryShare{}, fmt.Errorf("generate share token: %w", err)
	}
	share := HistoryShare{SharedFields: input.SharedFields, Token: base64.RawURLEncoding.EncodeToString(raw)}
	err := withTx(ctx, s.pool, "history share", func(tx pgx.Tx) error {
		if err := lockOwnedVehicle(ctx, tx, userID, vehicleID); err != nil {
			return err
		}
		var active int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM garage_history_shares
			WHERE vehicle_id = $1::uuid AND revoked_at IS NULL AND expires_at > now()
		`, vehicleID).Scan(&active); err != nil {
			return fmt.Errorf("count history shares: %w", err)
		}
		if active >= maxActiveShares {
			return echo.NewHTTPError(http.StatusConflict, "Too many active links; revoke one first")
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO garage_history_shares (vehicle_id, token_hash, show_plate, show_vin, show_prices, show_notes, expires_at)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, now() + make_interval(days => $7))
			RETURNING id::text, expires_at, created_at
		`, vehicleID, hashShareToken(share.Token), input.Plate, input.VIN, input.Prices, input.Notes, input.ExpiresInDays).Scan(&share.ID, &share.ExpiresAt, &share.CreatedAt); err != nil {
			return fmt.Errorf("create history share: %w", err)
		}
		return nil
	})
	if err != nil {
		return HistoryShare{}, err
	}
	return share, nil
}

func (s shareService) list(ctx context.Context, userID, vehicleID string) ([]HistoryShare, error) {
	if _, err := loadVehicle(ctx, s.pool, userID, vehicleID, s.currency); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, show_plate, show_vin, show_prices, show_notes, expires_at, created_at
		FROM garage_history_shares
		WHERE vehicle_id = $1::uuid AND revoked_at IS NULL AND expires_at > now()
		ORDER BY created_at DESC, id
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list history shares: %w", err)
	}
	shares, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (HistoryShare, error) {
		var share HistoryShare
		err := row.Scan(&share.ID, &share.Plate, &share.VIN, &share.Prices, &share.Notes, &share.ExpiresAt, &share.CreatedAt)
		return share, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan history shares: %w", err)
	}
	return shares, nil
}

func (s shareService) revoke(ctx context.Context, userID, shareID string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE garage_history_shares h SET revoked_at = now()
		FROM garage_vehicles v
		WHERE h.id = $1::uuid AND v.id = h.vehicle_id AND v.user_id = $2::uuid
			AND v.deleted_at IS NULL AND h.revoked_at IS NULL
	`, shareID, userID)
	if err != nil {
		return fmt.Errorf("revoke history share: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "Link not found")
	}
	return nil
}

// open gives the same answer to a wrong, expired and revoked token.
func (s shareService) open(ctx context.Context, token string) (SharedHistory, error) {
	history := SharedHistory{Currency: s.currency, Entries: []SharedEntry{}}
	var vehicleID, plate, vin string
	err := s.pool.QueryRow(ctx, `
		SELECT v.id::text, v.make, v.model, v.model_year, v.current_odometer_km, v.license_plate, v.vin,
			h.show_plate, h.show_vin, h.show_prices, h.show_notes, h.expires_at
		FROM garage_history_shares h JOIN garage_vehicles v ON v.id = h.vehicle_id
		WHERE h.token_hash = $1 AND h.revoked_at IS NULL AND h.expires_at > now() AND v.deleted_at IS NULL
	`, hashShareToken(token)).Scan(&vehicleID, &history.Make, &history.Model, &history.ModelYear, &history.OdometerKm, &plate, &vin,
		&history.Show.Plate, &history.Show.VIN, &history.Show.Prices, &history.Show.Notes, &history.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return SharedHistory{}, echo.NewHTTPError(http.StatusNotFound, "The link does not work any more")
	}
	if err != nil {
		return SharedHistory{}, fmt.Errorf("open history share: %w", err)
	}
	if history.Show.Plate {
		history.LicensePlate = &plate
	}
	if history.Show.VIN {
		history.VIN = &vin
	}
	entries, err := loadEntries(ctx, s.pool, vehicleID)
	if err != nil {
		return SharedHistory{}, err
	}
	for _, entry := range entries {
		shared := SharedEntry{Title: entry.Title, PerformedOn: entry.PerformedOn, OdometerKm: entry.OdometerKm, ServiceConfirmed: entry.ServiceConfirmed}
		if history.Show.Prices {
			shared.CostMinor = entry.CostMinor
		}
		if history.Show.Notes {
			shared.Notes = &entry.Notes
		}
		history.Entries = append(history.Entries, shared)
	}
	return history, nil
}
