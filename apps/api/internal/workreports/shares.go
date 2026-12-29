package workreports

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
	"github.com/labstack/echo/v4"
)

const (
	// shareTokenHeader carries the token, so that it never gets into request logs.
	shareTokenHeader = "Work-Report-Token"
	shareDays        = 90
)

// ReportShare is a link for a customer without an account. The token is
// returned once and stored only as a hash.
type ReportShare struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// SharedReport is what anybody with the link sees: no name, phone or photos.
type SharedReport struct {
	ServicePointID     string    `json:"service_point_id"`
	ServicePointName   string    `json:"service_point_name"`
	DocumentNumber     string    `json:"document_number"`
	VehicleDescription string    `json:"vehicle_description"`
	OdometerKm         *int      `json:"odometer_km"`
	PerformedOn        string    `json:"performed_on"`
	Recommendations    string    `json:"recommendations"`
	Currency           string    `json:"currency"`
	TotalMinor         int64     `json:"total_minor"`
	Items              []Item    `json:"items"`
	ExpiresAt          time.Time `json:"expires_at"`
	// IsClaimed tells that the report already belongs to an account.
	IsClaimed bool `json:"is_claimed"`
}

type claimInput struct {
	Token string `json:"token"`
}

func (input *claimInput) normalize() error {
	if input.Token == "" {
		return badRequest("token is required")
	}
	return nil
}

func (h *Handler) Share(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	return respond(c, http.StatusCreated, func(ids []string) (any, error) {
		return h.service.share(c.Request().Context(), userID(c), ids[0], ids[1])
	}, "point_id", "id")
}

func (h *Handler) GetShared(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	return respond(c, http.StatusOK, func([]string) (any, error) {
		return h.service.shared(c.Request().Context(), c.Request().Header.Get(shareTokenHeader))
	})
}

// Claim gives a report without a known client to the signed-in driver.
func (h *Handler) Claim(c echo.Context) error {
	var input claimInput
	return respondTo(c, http.StatusOK, &input, func([]string) (any, error) {
		id, err := h.service.claim(c.Request().Context(), userID(c), input.Token)
		return map[string]string{"id": id}, err
	})
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s service) share(ctx context.Context, userID, pointID, id string) (ReportShare, error) {
	if err := requireMember(ctx, s.pool, pointID, userID); err != nil {
		return ReportShare{}, err
	}
	report, err := loadPointReport(ctx, s.pool, pointID, id, false)
	if err != nil {
		return ReportShare{}, err
	}
	if report.Status != statusCompleted {
		return ReportShare{}, conflict("Send the report before sharing it")
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return ReportShare{}, fmt.Errorf("generate report link: %w", err)
	}
	share := ReportShare{Token: base64.RawURLEncoding.EncodeToString(raw)}
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO work_order_shares (work_order_id, token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + make_interval(days => $3)) RETURNING expires_at
	`, id, hashToken(share.Token), shareDays).Scan(&share.ExpiresAt); err != nil {
		return ReportShare{}, fmt.Errorf("create report link: %w", err)
	}
	return share, nil
}

// sharedReportID gives the same answer to a wrong and an expired link.
func sharedReportID(ctx context.Context, db querier, token string) (id string, expiresAt time.Time, err error) {
	err = db.QueryRow(ctx, `
		SELECT work_order_id::text, expires_at FROM work_order_shares WHERE token_hash = $1 AND expires_at > now()
	`, hashToken(token)).Scan(&id, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", expiresAt, notFound("The link does not work any more")
	}
	if err != nil {
		return "", expiresAt, fmt.Errorf("find report link: %w", err)
	}
	return id, expiresAt, nil
}

func (s service) shared(ctx context.Context, token string) (SharedReport, error) {
	id, expiresAt, err := sharedReportID(ctx, s.pool, token)
	if err != nil {
		return SharedReport{}, err
	}
	report, err := loadReport(ctx, s.pool, ` WHERE o.id = $1::uuid AND o.status = 'completed'`, id)
	if err != nil {
		return SharedReport{}, err
	}
	if err := addDetails(ctx, s.pool, &report); err != nil {
		return SharedReport{}, err
	}
	return SharedReport{
		ServicePointID: report.AutoServicePointID, ServicePointName: report.ServicePointName, DocumentNumber: report.DocumentNumber,
		VehicleDescription: report.VehicleDescription, OdometerKm: report.OdometerKm, PerformedOn: report.PerformedOn,
		Recommendations: report.Recommendations, Currency: report.Currency, TotalMinor: report.TotalMinor,
		Items: report.Items, ExpiresAt: expiresAt, IsClaimed: report.clientID != nil,
	}, nil
}

func (s service) claim(ctx context.Context, userID, token string) (string, error) {
	var id string
	err := withTx(ctx, s.pool, "claim work report", func(tx pgx.Tx) error {
		var err error
		if id, _, err = sharedReportID(ctx, tx, token); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE work_orders SET client_id = $2::uuid
			WHERE id = $1::uuid AND status = 'completed' AND (client_id IS NULL OR client_id = $2::uuid)
		`, id, userID)
		if err != nil {
			return fmt.Errorf("link report to the client: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return conflict("The report already belongs to another account")
		}
		if _, err := tx.Exec(ctx, `UPDATE visits SET client_id = $2::uuid WHERE work_order_id = $1::uuid AND client_id IS NULL`, id, userID); err != nil {
			return fmt.Errorf("link visit to the client: %w", err)
		}
		return nil
	})
	return id, err
}
