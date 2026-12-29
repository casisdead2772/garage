package notifications

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/messaging"
	"pasat/apps/api/internal/request"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

const (
	defaultPage = 30
	maxPage     = 100
)

type Handler struct {
	store    store
	telegram *messaging.Telegram
	sms      bool
}

// NewHandler takes a nil client when Telegram is not configured.
func NewHandler(pool *pgxpool.Pool, telegram *messaging.Telegram, smsAvailable bool) *Handler {
	return &Handler{store: store{pool}, telegram: telegram, sms: smsAvailable}
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	own := e.Group("/api/v1/notifications", requireAuth)
	own.GET("", h.list)
	own.GET("/unread", h.unread)
	own.POST("/read", h.read)
	own.GET("/settings", h.getPreferences)
	own.PUT("/settings", h.putPreferences)
	own.GET("/telegram", h.personalTelegram)
	own.POST("/telegram-link", h.createPersonalTelegramLink)
	own.DELETE("/telegram", h.disconnectPersonalTelegram)

	point := e.Group("/api/v1/service/points/:point_id/notifications", requireAuth)
	point.GET("", h.getService)
	point.PUT("/members/:user_id", h.putMember)
	point.POST("/telegram-link", h.createTelegramLink)
	point.DELETE("/telegram", h.disconnectTelegram)
}

type Notification struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Link      string     `json:"link"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}

// visibleNotifications hides messages about a service from its former members.
const visibleNotifications = `
	n.user_id = $1::uuid AND (n.auto_service_point_id IS NULL OR EXISTS (
		SELECT 1 FROM auto_service_point_memberships m
		WHERE m.auto_service_point_id = n.auto_service_point_id AND m.user_id = n.user_id AND m.status = 'active'
	))
`

func (h *Handler) list(c echo.Context) error {
	limit := defaultPage
	if raw := c.QueryParam("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > maxPage {
			return echo.NewHTTPError(http.StatusBadRequest, "limit must be an integer between 1 and 100")
		}
		limit = value
	}
	var before *time.Time
	beforeID := "00000000-0000-0000-0000-000000000000"
	if raw := c.QueryParam("cursor"); raw != "" {
		at, id, ok := decodeCursor(raw)
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid cursor")
		}
		before, beforeID = &at, id
	}
	rows, err := h.store.pool.Query(c.Request().Context(), `
		SELECT n.id::text, n.kind, n.title, n.body, n.link, n.created_at, n.read_at
		FROM notifications n
		WHERE `+visibleNotifications+`
			AND ($2::timestamptz IS NULL OR (n.created_at, n.id) < ($2::timestamptz, $3::uuid))
		ORDER BY n.created_at DESC, n.id DESC
		LIMIT $4
	`, userID(c), before, beforeID, limit+1)
	if err != nil {
		return fmt.Errorf("list notifications: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Notification, error) {
		var item Notification
		err := row.Scan(&item.ID, &item.Kind, &item.Title, &item.Body, &item.Link, &item.CreatedAt, &item.ReadAt)
		return item, err
	})
	if err != nil {
		return fmt.Errorf("scan notifications: %w", err)
	}
	var next *string
	if len(items) > limit {
		items = items[:limit]
		last := items[limit-1]
		cursor := base64.RawURLEncoding.EncodeToString([]byte(last.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + last.ID))
		next = &cursor
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}

func decodeCursor(raw string) (time.Time, string, bool) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return time.Time{}, "", false
	}
	stamp, id, found := strings.Cut(string(decoded), "|")
	at, err := time.Parse(time.RFC3339Nano, stamp)
	return at, id, found && err == nil && uuidPattern.MatchString(id)
}

func (h *Handler) unread(c echo.Context) error {
	var count int
	if err := h.store.pool.QueryRow(c.Request().Context(), `
		SELECT count(*) FROM notifications n WHERE n.read_at IS NULL AND `+visibleNotifications, userID(c)).Scan(&count); err != nil {
		return fmt.Errorf("count unread notifications: %w", err)
	}
	return c.JSON(http.StatusOK, map[string]int{"count": count})
}

// read marks the named notifications, or everything up to the newest one that
// the page has shown: a message that arrives meanwhile stays unread.
func (h *Handler) read(c echo.Context) error {
	var input struct {
		IDs    []string   `json:"ids"`
		Before *time.Time `json:"before"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if (len(input.IDs) == 0) == (input.Before == nil) || len(input.IDs) > maxPage {
		return echo.NewHTTPError(http.StatusBadRequest, "Either ids (at most 100) or before is required")
	}
	for _, id := range input.IDs {
		if !uuidPattern.MatchString(id) {
			return echo.NewHTTPError(http.StatusBadRequest, "ids must contain UUIDs")
		}
	}
	if _, err := h.store.pool.Exec(c.Request().Context(), `
		UPDATE notifications SET read_at = now()
		WHERE user_id = $1::uuid AND read_at IS NULL
			AND (id = ANY($2::uuid[]) OR created_at <= $3::timestamptz)
	`, userID(c), input.IDs, input.Before); err != nil {
		return fmt.Errorf("mark notifications as read: %w", err)
	}
	return c.NoContent(http.StatusNoContent)
}

// Preferences belong to the person and apply to visits and services alike.
type Preferences struct {
	SMSChanges   bool   `json:"sms_changes"`
	SMSReminders bool   `json:"sms_reminders"`
	QuietEnabled bool   `json:"quiet_enabled"`
	QuietFrom    string `json:"quiet_from"`
	QuietTo      string `json:"quiet_to"`
}

func (h *Handler) preferences(ctx context.Context, userID string) (Preferences, error) {
	var item Preferences
	err := h.store.pool.QueryRow(ctx, `
		SELECT COALESCE(q.sms_changes, true), COALESCE(q.sms_reminders, false), COALESCE(q.quiet_enabled, true),
			COALESCE(to_char(q.quiet_from, 'HH24:MI'), '22:00'), COALESCE(to_char(q.quiet_to, 'HH24:MI'), '08:00')
		FROM users u LEFT JOIN notification_preferences q ON q.user_id = u.id
		WHERE u.id = $1::uuid
	`, userID).Scan(&item.SMSChanges, &item.SMSReminders, &item.QuietEnabled, &item.QuietFrom, &item.QuietTo)
	if err != nil {
		return Preferences{}, fmt.Errorf("load notification preferences: %w", err)
	}
	return item, nil
}

func (h *Handler) getPreferences(c echo.Context) error {
	item, err := h.preferences(c.Request().Context(), userID(c))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handler) putPreferences(c echo.Context) error {
	var input Preferences
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	from, fromErr := time.Parse("15:04", input.QuietFrom)
	to, toErr := time.Parse("15:04", input.QuietTo)
	if fromErr != nil || toErr != nil || from.Equal(to) {
		return echo.NewHTTPError(http.StatusBadRequest, "quiet_from and quiet_to must be different times in HH:MM format")
	}
	if _, err := h.store.pool.Exec(c.Request().Context(), `
		INSERT INTO notification_preferences (user_id, sms_changes, sms_reminders, quiet_enabled, quiet_from, quiet_to)
		VALUES ($1::uuid, $2, $3, $4, $5::text::time, $6::text::time)
		ON CONFLICT (user_id) DO UPDATE SET
			sms_changes = EXCLUDED.sms_changes, sms_reminders = EXCLUDED.sms_reminders,
			quiet_enabled = EXCLUDED.quiet_enabled, quiet_from = EXCLUDED.quiet_from,
			quiet_to = EXCLUDED.quiet_to, updated_at = now()
	`, userID(c), input.SMSChanges, input.SMSReminders, input.QuietEnabled, input.QuietFrom, input.QuietTo); err != nil {
		return fmt.Errorf("save notification preferences: %w", err)
	}
	return h.getPreferences(c)
}

type memberView struct {
	UserID            string          `json:"user_id"`
	Name              string          `json:"name"`
	Role              string          `json:"role"`
	IsYou             bool            `json:"is_you"`
	TelegramConnected bool            `json:"telegram_connected"`
	Settings          ServiceSettings `json:"settings"`
}

type serviceView struct {
	TelegramConfigured bool         `json:"telegram_configured"`
	SMSAvailable       bool         `json:"sms_available"`
	Members            []memberView `json:"members"`
}

// getService shows the owner everybody, and every other member themselves.
func (h *Handler) getService(c echo.Context) error {
	view, err := h.serviceView(c)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, view)
}

func (h *Handler) serviceView(c echo.Context) (serviceView, error) {
	pointID, actor, err := h.actor(c)
	if err != nil {
		return serviceView{}, err
	}
	people := []member{actor}
	if actor.Role == "owner" {
		if people, err = h.store.members(c.Request().Context(), pointID, ""); err != nil {
			return serviceView{}, err
		}
	}
	view := serviceView{TelegramConfigured: h.telegram != nil, SMSAvailable: h.sms, Members: make([]memberView, 0, len(people))}
	for _, person := range people {
		name := person.Name
		if name == "" {
			name = messaging.MaskPhone(person.Phone)
		}
		view.Members = append(view.Members, memberView{
			UserID: person.UserID, Name: name, Role: person.Role, IsYou: person.UserID == actor.UserID,
			TelegramConnected: person.ChatID != nil, Settings: person.Settings,
		})
	}
	return view, nil
}

// actor is the caller as an active member of the point in the path.
func (h *Handler) actor(c echo.Context) (string, member, error) {
	pointID := c.Param("point_id")
	if !uuidPattern.MatchString(pointID) {
		return "", member{}, echo.NewHTTPError(http.StatusBadRequest, "point_id must be a UUID")
	}
	person, found, err := h.store.member(c.Request().Context(), pointID, userID(c))
	if err != nil {
		return "", member{}, err
	}
	if !found {
		return "", member{}, echo.NewHTTPError(http.StatusNotFound, "Service point not found")
	}
	return pointID, person, nil
}

func (h *Handler) putMember(c echo.Context) error {
	pointID, actor, err := h.actor(c)
	if err != nil {
		return err
	}
	target := strings.ToLower(c.Param("user_id"))
	if !uuidPattern.MatchString(target) {
		return echo.NewHTTPError(http.StatusBadRequest, "user_id must be a UUID")
	}
	if target != actor.UserID && actor.Role != "owner" {
		return echo.NewHTTPError(http.StatusForbidden, "Only the owner can change the settings of other members")
	}
	var input ServiceSettings
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	result, err := h.store.pool.Exec(c.Request().Context(), `
		INSERT INTO service_notification_settings (auto_service_point_id, user_id, new_bookings, changes, morning_list, sms)
		SELECT m.auto_service_point_id, m.user_id, $3, $4, $5, $6
		FROM auto_service_point_memberships m
		WHERE m.auto_service_point_id = $1::uuid AND m.user_id = $2::uuid AND m.status = 'active'
		ON CONFLICT (auto_service_point_id, user_id) DO UPDATE SET
			new_bookings = EXCLUDED.new_bookings, changes = EXCLUDED.changes,
			morning_list = EXCLUDED.morning_list, sms = EXCLUDED.sms, updated_at = now()
	`, pointID, target, input.NewBookings, input.Changes, input.MorningList, input.SMS)
	if err != nil {
		return fmt.Errorf("save service notification settings: %w", err)
	}
	if result.RowsAffected() == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "Member not found")
	}
	return h.getService(c)
}

func (h *Handler) createTelegramLink(c echo.Context) error {
	if h.telegram == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Telegram is not configured")
	}
	pointID, actor, err := h.actor(c)
	if err != nil {
		return err
	}
	return h.telegramLink(c, pointID, actor.UserID)
}

func (h *Handler) telegramLink(c echo.Context, pointID, userID string) error {
	username, err := h.telegram.Username(c.Request().Context())
	if err != nil {
		var refused *messaging.DeliveryError
		if errors.As(err, &refused) {
			return echo.NewHTTPError(http.StatusServiceUnavailable, "Telegram is temporarily unavailable")
		}
		return err
	}
	token, expiresAt, err := h.store.createTelegramToken(c.Request().Context(), pointID, userID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]any{
		"url": "https://t.me/" + username + "?start=" + token, "expires_at": expiresAt,
	})
}

func (h *Handler) disconnectTelegram(c echo.Context) error {
	pointID, actor, err := h.actor(c)
	if err != nil {
		return err
	}
	if _, err := h.store.pool.Exec(c.Request().Context(), `
		DELETE FROM telegram_connections WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid
	`, pointID, actor.UserID); err != nil {
		return fmt.Errorf("disconnect telegram: %w", err)
	}
	return h.getService(c)
}

// personalTelegram tells whether the driver gets messages in Telegram.
func (h *Handler) personalTelegram(c echo.Context) error {
	var connected bool
	if err := h.store.pool.QueryRow(c.Request().Context(), `
		SELECT EXISTS (SELECT 1 FROM personal_telegram_connections WHERE user_id = $1::uuid)
	`, userID(c)).Scan(&connected); err != nil {
		return fmt.Errorf("load personal telegram: %w", err)
	}
	return c.JSON(http.StatusOK, map[string]bool{"configured": h.telegram != nil, "connected": connected})
}

func (h *Handler) createPersonalTelegramLink(c echo.Context) error {
	if h.telegram == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Telegram is not configured")
	}
	return h.telegramLink(c, "", userID(c))
}

func (h *Handler) disconnectPersonalTelegram(c echo.Context) error {
	if _, err := h.store.pool.Exec(c.Request().Context(), `DELETE FROM personal_telegram_connections WHERE user_id = $1::uuid`, userID(c)); err != nil {
		return fmt.Errorf("disconnect personal telegram: %w", err)
	}
	return h.personalTelegram(c)
}

// userID is safe because every route is registered behind requireAuth.
func userID(c echo.Context) string {
	return auth.PrincipalFromContext(c).UserID
}
