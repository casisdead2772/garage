package notifications

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/messaging"
	"pasat/apps/api/internal/outbox"
)

const (
	// telegramPollLock is the advisory lock of the one replica that reads updates:
	// Telegram refuses two readers of one bot.
	telegramPollLock  = 7_215_401
	telegramRetry     = 10 * time.Second
	telegramLinkTTL   = 15 * time.Minute
	updateTimeout     = 20 * time.Second
	actionConfirm     = "confirm"
	actionReject      = "reject"
	noAccessText      = "Доступ к этому сервису закрыт."
	tryAgainText      = "Не получилось. Попробуйте ещё раз."
	startWithoutToken = "Чтобы получать сообщения, откройте на сайте «Уведомления» и нажмите «Подключить Telegram». Для записей сервиса это же есть в кабинете."
)

var callbackPattern = regexp.MustCompile(`^(confirm|reject):([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}):([0-9]{1,9})$`)

// decisionButtons are offered only while the request waits for the service. The
// version in the data makes an old message harmless.
func decisionButtons(v visit) [][]messaging.Button {
	if v.Record != outbox.AggregateRequest || v.Status != "pending" {
		return nil
	}
	data := func(action string) string { return fmt.Sprintf("%s:%s:%d", action, v.ID, v.Version) }
	return [][]messaging.Button{{
		{Text: "Принять", Data: data(actionConfirm)},
		{Text: "Отклонить", Data: data(actionReject)},
	}}
}

// telegramAcceptsLink reports whether a button may carry the address: Telegram
// refuses the whole message when it points to a local machine.
func telegramAcceptsLink(publicURL string) bool {
	parsed, err := url.Parse(publicURL)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	if _, err := netip.ParseAddr(host); err == nil {
		return false
	}
	return strings.Contains(host, ".") && !strings.HasSuffix(host, ".local") && !strings.HasSuffix(host, ".localhost")
}

func (d *Dispatcher) pollTelegram(ctx context.Context) {
	for ctx.Err() == nil {
		if err := d.pollWhileLocked(ctx); err != nil && ctx.Err() == nil {
			d.logger.Warn("telegram updates stopped", slog.String("error", err.Error()))
		}
		timer := time.NewTimer(telegramRetry)
		select {
		case <-ctx.Done():
		case <-timer.C:
		}
		timer.Stop()
	}
}

// pollWhileLocked returns nil at once when another replica reads the updates.
// The lock belongs to the connection, so a dead replica releases it by itself.
func (d *Dispatcher) pollWhileLocked(ctx context.Context) error {
	conn, err := d.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("connect for telegram lock: %w", err)
	}
	defer conn.Release()
	var locked bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, telegramPollLock).Scan(&locked); err != nil {
		return fmt.Errorf("lock telegram updates: %w", err)
	}
	if !locked {
		return nil
	}
	defer func() {
		// Closing the session is the one way to unlock that cannot half-fail.
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		_ = conn.Conn().Close(closeCtx)
	}()

	offset := int64(0)
	for ctx.Err() == nil {
		// A lost connection means a lost lock.
		if err := conn.Ping(ctx); err != nil {
			return fmt.Errorf("telegram lock is lost: %w", err)
		}
		updates, err := d.options.Telegram.Updates(ctx, offset)
		if err != nil {
			return err
		}
		for _, update := range updates {
			if ctx.Err() != nil {
				return nil // unconfirmed updates come again
			}
			offset = update.ID + 1
			d.handleUpdate(ctx, update)
		}
	}
	return nil
}

func (d *Dispatcher) handleUpdate(parent context.Context, update messaging.TelegramUpdate) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), updateTimeout)
	defer cancel()
	defer func() {
		if value := recover(); value != nil {
			d.logger.Error("telegram update panicked", slog.String("stack", string(debug.Stack())))
		}
	}()
	var err error
	switch {
	case update.Callback != nil:
		err = d.handleButton(ctx, *update.Callback)
	case update.Message != nil && update.Message.From != nil && update.Message.Chat.Type == "private":
		err = d.handleMessage(ctx, *update.Message)
	}
	if err != nil {
		d.logger.Error("telegram update failed", slog.Int64("update_id", update.ID), slog.String("error", err.Error()))
	}
}

func (d *Dispatcher) handleMessage(ctx context.Context, incoming messaging.TelegramMessage) error {
	reply := func(text string) error {
		return d.options.Telegram.Send(ctx, messaging.Message{To: strconv.FormatInt(incoming.Chat.ID, 10), Text: text, Purpose: messaging.PurposeVisit})
	}
	command, argument, _ := strings.Cut(strings.TrimSpace(incoming.Text), " ")
	switch command {
	case "/start":
		if argument = strings.TrimSpace(argument); argument == "" {
			return reply(startWithoutToken)
		}
		name, linked, err := d.store.linkTelegram(ctx, argument, incoming.Chat.ID)
		if err != nil {
			return errors.Join(err, reply(tryAgainText))
		}
		if !linked {
			return reply("Ссылка устарела или уже использована. Получите новую на сайте, в уведомлениях.")
		}
		if name == "" {
			return reply("Готово. Напоминания о визитах и обслуживании машины будут приходить сюда. Отключить: /stop")
		}
		return reply("Готово. Записи и заявки сервиса «" + cut(name, 80) + "» будут приходить сюда. Отключить: /stop")
	case "/stop":
		count, err := d.store.disconnectChat(ctx, incoming.Chat.ID)
		if err != nil {
			return errors.Join(err, reply(tryAgainText))
		}
		if count == 0 {
			return reply("Уведомления и так отключены.")
		}
		return reply("Уведомления отключены. Подключить снова можно на сайте.")
	default:
		return reply(startWithoutToken)
	}
}

// handleButton trusts nothing in the message except the id of the person who
// pressed: access, status and version are read again.
func (d *Dispatcher) handleButton(ctx context.Context, callback messaging.TelegramCallback) error {
	answer := func(text string) error { return d.options.Telegram.AnswerCallback(ctx, callback.ID, text) }
	replace := func(text string) {
		if callback.Message == nil {
			return
		}
		// The decision is already saved. An unchanged text is refused by Telegram, which is fine.
		if err := d.options.Telegram.ReplaceText(ctx, callback.Message.Chat.ID, callback.Message.ID, text); err != nil {
			d.logger.Warn("telegram message was not updated", slog.String("error", err.Error()))
		}
	}
	parts := callbackPattern.FindStringSubmatch(callback.Data)
	if parts == nil {
		return answer("Эта кнопка больше не работает.")
	}
	action, requestID := parts[1], parts[2]
	version, _ := strconv.Atoi(parts[3])

	userID, pointID, err := d.store.telegramActor(ctx, requestID, callback.From.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		replace(noAccessText)
		return answer(noAccessText)
	}
	if err != nil {
		return errors.Join(err, answer(tryAgainText))
	}
	if action == actionConfirm {
		err = d.decisions.Confirm(ctx, userID, pointID, requestID, version)
	} else {
		err = d.decisions.Reject(ctx, userID, pointID, requestID, version)
	}
	var refused *echo.HTTPError
	if err != nil && !errors.As(err, &refused) {
		return errors.Join(err, answer(tryAgainText))
	}
	if refused != nil && (refused.Code == http.StatusForbidden || refused.Code == http.StatusNotFound) {
		replace(noAccessText)
		return answer(noAccessText)
	}

	v, found, err := d.store.visit(ctx, outbox.AggregateRequest, requestID)
	if err != nil || !found {
		return errors.Join(err, answer(tryAgainText))
	}
	// Still the same request: the time itself cannot be accepted.
	if refused != nil && v.Version == version {
		return answer("Это время уже занято или прошло. Предложите другое в кабинете.")
	}
	state := requestState(v)
	replace(lines(state, longTime(v.StartsAt, v.Zone), cut(v.ServiceName, 80), cut(v.Vehicle, 80), cut(v.PointName, 80),
		d.options.PublicURL+bookingsPath(v.PointID)))
	if refused != nil {
		return answer("Уже решено: " + strings.ToLower(state))
	}
	return answer(state)
}

func requestState(v visit) string {
	switch v.Status {
	case "confirmed":
		return "Заявка принята"
	case "rejected":
		return "Заявка отклонена"
	case "proposed":
		return "Клиенту предложено другое время"
	case "cancelled":
		return "Заявка отменена"
	case "pending":
		return "Заявка изменилась, ждёт решения"
	default:
		return "Заявка закрыта"
	}
}

// telegramActor finds the member behind a chat. A private chat has the id of its user.
func (s store) telegramActor(ctx context.Context, requestID string, telegramUserID int64) (userID, pointID string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT t.user_id::text, t.auto_service_point_id::text
		FROM booking_requests r
		JOIN telegram_connections t ON t.auto_service_point_id = r.auto_service_point_id AND t.chat_id = $2
		JOIN auto_service_point_memberships m
			ON m.auto_service_point_id = t.auto_service_point_id AND m.user_id = t.user_id AND m.status = 'active'
		JOIN users u ON u.id = t.user_id AND u.status = 'active'
		WHERE r.id = $1::uuid
	`, requestID, telegramUserID).Scan(&userID, &pointID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		err = fmt.Errorf("find telegram member: %w", err)
	}
	return userID, pointID, err
}

// DisconnectMember forgets the chat and the unused link of a person who loses
// access to a service. Call it in the transaction that ends the membership,
// after the membership has been changed.
//
// It is housekeeping, so that joining again does not silently resume the
// messages. The protection itself is the check of active membership before
// every message and every pressed button.
func DisconnectMember(ctx context.Context, tx pgx.Tx, pointID, userID string) error {
	for _, table := range []string{"telegram_connections", "telegram_link_tokens"} {
		if _, err := tx.Exec(ctx, `
			DELETE FROM `+table+` WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid
		`, pointID, userID); err != nil {
			return fmt.Errorf("disconnect telegram of a former member: %w", err)
		}
	}
	return nil
}

// createTelegramToken replaces the previous unused link of the member. Without a point
// it is the link for the personal chat.
func (s store) createTelegramToken(ctx context.Context, pointID, userID string) (token string, expiresAt time.Time, err error) {
	random := make([]byte, 24)
	if _, err := rand.Read(random); err != nil {
		return "", time.Time{}, fmt.Errorf("generate telegram link: %w", err)
	}
	token = base64.RawURLEncoding.EncodeToString(random)
	hash := sha256.Sum256([]byte(token))
	err = s.pool.QueryRow(ctx, `
		INSERT INTO telegram_link_tokens (token_hash, auto_service_point_id, user_id, expires_at)
		VALUES ($1, NULLIF($2, '')::uuid, $3::uuid, now() + $4::interval)
		ON CONFLICT (auto_service_point_id, user_id) DO UPDATE SET
			token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at, created_at = now()
		RETURNING expires_at
	`, hash[:], pointID, userID, telegramLinkTTL).Scan(&expiresAt)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("store telegram link: %w", err)
	}
	return token, expiresAt, nil
}

// linkTelegram uses the link up and connects the chat, if the person still has
// access to the service. The name is empty for a personal chat.
func (s store) linkTelegram(ctx context.Context, token string, chatID int64) (pointName string, linked bool, err error) {
	hash := sha256.Sum256([]byte(token))
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", false, fmt.Errorf("begin telegram link: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var pointID, userID string
	err = tx.QueryRow(ctx, `
		DELETE FROM telegram_link_tokens WHERE token_hash = $1 AND expires_at > now()
		RETURNING COALESCE(auto_service_point_id::text, ''), user_id::text
	`, hash[:]).Scan(&pointID, &userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("use telegram link: %w", err)
	}
	if pointID == "" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO personal_telegram_connections (user_id, chat_id) VALUES ($1::uuid, $2)
			ON CONFLICT (user_id) DO UPDATE SET chat_id = EXCLUDED.chat_id, created_at = now()
		`, userID, chatID); err != nil {
			return "", false, fmt.Errorf("connect personal telegram: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return "", false, fmt.Errorf("commit telegram link: %w", err)
		}
		return "", true, nil
	}
	// The lock makes a simultaneous removal of the member wait, so DisconnectMember finds the chat.
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(NULLIF(p.name_ru, ''), p.name)
		FROM auto_service_point_memberships m
		JOIN auto_service_points p ON p.id = m.auto_service_point_id
		JOIN users u ON u.id = m.user_id AND u.status = 'active'
		WHERE m.auto_service_point_id = $1::uuid AND m.user_id = $2::uuid AND m.status = 'active'
		FOR SHARE OF m
	`, pointID, userID).Scan(&pointName)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, tx.Commit(ctx)
	}
	if err != nil {
		return "", false, fmt.Errorf("check telegram member: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM telegram_connections
		WHERE auto_service_point_id = $1::uuid AND (chat_id = $2 OR user_id = $3::uuid)
	`, pointID, chatID, userID); err != nil {
		return "", false, fmt.Errorf("replace telegram chat: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO telegram_connections (auto_service_point_id, user_id, chat_id) VALUES ($1::uuid, $2::uuid, $3)
	`, pointID, userID, chatID); err != nil {
		return "", false, fmt.Errorf("connect telegram chat: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", false, fmt.Errorf("commit telegram link: %w", err)
	}
	return pointName, true, nil
}
