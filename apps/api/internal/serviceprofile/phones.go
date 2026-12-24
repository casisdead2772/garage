package serviceprofile

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/phonenumber"
	"pasat/apps/api/internal/request"
)

const maxPointPhones = 10

// PointPhone is one number of a card. The primary one is the public phone and
// changes only together with the profile.
type PointPhone struct {
	ID        string `json:"id"`
	Phone     string `json:"phone"`
	Label     string `json:"label"`
	IsPrimary bool   `json:"is_primary"`
}

// SetPrimaryPhone keeps the phone list in step with the public phone of the
// card. Call it in the transaction that writes auto_service_points.phone; nil
// means that the card has no public phone. The previous public number leaves
// the list, unless somebody had added it there separately.
func (s *Store) SetPrimaryPhone(ctx context.Context, tx pgx.Tx, pointID string, phone *string) error {
	if _, err := tx.Exec(ctx, `
		DELETE FROM service_point_phones
		WHERE auto_service_point_id = $1::uuid AND is_primary AND source = 'card' AND phone IS DISTINCT FROM $2
	`, pointID, phone); err != nil {
		return fmt.Errorf("remove previous primary phone: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE service_point_phones SET is_primary = false
		WHERE auto_service_point_id = $1::uuid AND is_primary AND phone IS DISTINCT FROM $2
	`, pointID, phone); err != nil {
		return fmt.Errorf("release primary phone: %w", err)
	}
	if phone == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO service_point_phones (auto_service_point_id, phone, source, is_primary)
		VALUES ($1::uuid, $2, 'card', true)
		ON CONFLICT (auto_service_point_id, phone) DO UPDATE SET is_primary = true
	`, pointID, *phone); err != nil {
		return fmt.Errorf("save primary phone: %w", err)
	}
	return nil
}

func (h *Handler) ListPhones(c echo.Context) error      { return h.changePhones(c, false, nil) }
func (h *Handler) AdminListPhones(c echo.Context) error { return h.changePhones(c, true, nil) }

func (h *Handler) AddPhone(c echo.Context) error      { return h.addPhone(c, false) }
func (h *Handler) AdminAddPhone(c echo.Context) error { return h.addPhone(c, true) }

func (h *Handler) RemovePhone(c echo.Context) error      { return h.removePhone(c, false) }
func (h *Handler) AdminRemovePhone(c echo.Context) error { return h.removePhone(c, true) }

func (h *Handler) addPhone(c echo.Context, admin bool) error {
	var input struct {
		Phone string `json:"phone"`
		Label string `json:"label"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	phone, err := phonenumber.Normalize(input.Phone)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Phone must use international E.164 format")
	}
	label := strings.TrimSpace(input.Label)
	if len([]rune(label)) > 60 {
		return echo.NewHTTPError(http.StatusBadRequest, "Label must contain at most 60 characters")
	}
	source := "member"
	if admin {
		source = "admin"
	}
	return h.changePhones(c, admin, func(ctx context.Context, tx pgx.Tx, pointID string) error {
		var count int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM service_point_phones WHERE auto_service_point_id = $1::uuid
		`, pointID).Scan(&count); err != nil {
			return fmt.Errorf("count service point phones: %w", err)
		}
		if count >= maxPointPhones {
			return echo.NewHTTPError(http.StatusConflict, "A card can have at most 10 phones")
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO service_point_phones (auto_service_point_id, phone, label, source) VALUES ($1::uuid, $2, $3, $4)
		`, pointID, phone, label, source)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return echo.NewHTTPError(http.StatusConflict, "This phone is already on the card")
		}
		if err != nil {
			return fmt.Errorf("add service point phone: %w", err)
		}
		return nil
	})
}

func (h *Handler) removePhone(c echo.Context, admin bool) error {
	phoneID := c.Param("phone_id")
	if !uuidPattern.MatchString(phoneID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid phone id")
	}
	return h.changePhones(c, admin, func(ctx context.Context, tx pgx.Tx, pointID string) error {
		result, err := tx.Exec(ctx, `
			DELETE FROM service_point_phones
			WHERE id = $1::uuid AND auto_service_point_id = $2::uuid AND NOT is_primary
		`, phoneID, pointID)
		if err != nil {
			return fmt.Errorf("remove service point phone: %w", err)
		}
		if result.RowsAffected() == 0 {
			return echo.NewHTTPError(http.StatusNotFound, "Additional phone not found")
		}
		return nil
	})
}

// changePhones checks access, applies the change and answers with the new list.
// Reading follows the same rule: additional numbers are not public.
func (h *Handler) changePhones(c echo.Context, admin bool, change func(context.Context, pgx.Tx, string) error) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	ctx, store := c.Request().Context(), h.service().store
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin service point phones: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if admin {
		if _, err := store.LockAdminPoint(ctx, tx, pointID); errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
		} else if err != nil {
			return fmt.Errorf("lock service point phones: %w", err)
		}
	} else if err := store.LockManagedPoint(ctx, tx, pointID, auth.PrincipalFromContext(c).UserID, nil); err != nil {
		return err
	}
	if change != nil {
		if err := change(ctx, tx, pointID); err != nil {
			return err
		}
	}
	rows, err := tx.Query(ctx, `
		SELECT id::text, phone, label, is_primary FROM service_point_phones
		WHERE auto_service_point_id = $1::uuid ORDER BY is_primary DESC, created_at, phone
	`, pointID)
	if err != nil {
		return fmt.Errorf("list service point phones: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[PointPhone])
	if err != nil {
		return fmt.Errorf("scan service point phones: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit service point phones: %w", err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}
