package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/outbox"
)

// Events about a dispute over the ownership of a service. The decisions are
// "appeal." and the final status of the appeal.
const (
	AppealOwnerAsked    = "appeal.owner_asked"
	AppealApproved      = "appeal.approved"
	AppealDeclined      = "appeal.declined"
	AppealOwnershipLost = "appeal.ownership_lost"
	appealReminder      = "appeal.owner_reminder"
)

var appealEvents = []string{AppealOwnerAsked, AppealApproved, AppealDeclined, AppealOwnershipLost, appealReminder}

// appealReminderBefore is when an owner who has not answered is asked again.
const appealReminderBefore = 24 * time.Hour

type appealPayload struct {
	AppealID string `json:"appeal_id"`
	PointID  string `json:"point_id"`
	// Deadline is set for the question to the owner and its reminder. A new
	// deadline is a new question and makes the old messages stale.
	Deadline *time.Time `json:"deadline,omitempty"`
	// UserID is set for a decision.
	UserID string `json:"user_id,omitempty"`
}

func appealKey(appealID, stage string, deadline time.Time) string {
	return fmt.Sprintf("appeal:%s:%s:%d", appealID, stage, deadline.UnixMicro())
}

// AddAppealQuestion sends the question to all owners outside the site. Call it
// in the transaction that sets the deadline.
func AddAppealQuestion(ctx context.Context, tx pgx.Tx, appealID, pointID string, deadline time.Time) error {
	_, err := outbox.Add(ctx, tx, outbox.NewEvent{
		Type: AppealOwnerAsked, AggregateType: "ownership_appeal", AggregateID: appealID,
		Key:     appealKey(appealID, "asked", deadline),
		Payload: appealPayload{AppealID: appealID, PointID: pointID, Deadline: &deadline},
	})
	return err
}

// AddAppealDecision sends one decision to one person outside the site.
func AddAppealDecision(ctx context.Context, tx pgx.Tx, kind, appealID, pointID, userID string) error {
	_, err := outbox.Add(ctx, tx, outbox.NewEvent{
		Type: kind, AggregateType: "ownership_appeal", AggregateID: appealID,
		Key:     kind + ":" + appealID + ":" + userID,
		Payload: appealPayload{AppealID: appealID, PointID: pointID, UserID: userID},
	})
	return err
}

func (d *Dispatcher) scheduleAppealReminders(ctx context.Context) error {
	now := d.now()
	rows, err := d.pool.Query(ctx, `
		SELECT id::text, auto_service_point_id::text, owner_deadline
		FROM ownership_appeals
		WHERE status IN ('sent', 'under_review') AND owner_responded_at IS NULL
			AND owner_deadline > $1 AND owner_deadline <= $2
	`, now, now.Add(appealReminderBefore))
	if err != nil {
		return fmt.Errorf("find unanswered appeals: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (appealPayload, error) {
		var item appealPayload
		err := row.Scan(&item.AppealID, &item.PointID, &item.Deadline)
		return item, err
	})
	if err != nil {
		return fmt.Errorf("scan unanswered appeals: %w", err)
	}
	for _, item := range items {
		if err := d.store.add(ctx, outbox.NewEvent{
			Type: appealReminder, AggregateType: "ownership_appeal", AggregateID: item.AppealID,
			Key: appealKey(item.AppealID, "reminder", *item.Deadline), Payload: item,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (d *Dispatcher) expandAppeal(ctx context.Context, event outbox.Event) error {
	var payload appealPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return outbox.Permanent(errors.New("unreadable appeal payload"))
	}
	userIDs := []string{payload.UserID}
	if payload.UserID == "" {
		members, err := d.store.members(ctx, payload.PointID, "")
		if err != nil {
			return err
		}
		userIDs = userIDs[:0]
		for _, person := range members {
			if person.Role == "owner" {
				userIDs = append(userIDs, person.UserID)
			}
		}
	}
	for _, userID := range userIDs {
		person, text, err := d.appealNotice(ctx, event.Type, userID, payload)
		if err != nil {
			return err
		}
		// The other in-app messages are written together with the change itself.
		if event.Type == appealReminder {
			if err := d.store.addNotification(ctx, userID, payload.PointID, event.Type, event.Key, text); err != nil {
				return err
			}
		}
		if err := d.enqueueNotice(ctx, event, person, delivery{Kind: event.Type, Audience: "appeal", UserID: userID, Appeal: &payload}); err != nil {
			return err
		}
	}
	return nil
}

// appealNotice checks that the message is still true. It names neither the
// applicant nor the documents nor the comment of the administrator: those stay
// on the site.
func (d *Dispatcher) appealNotice(ctx context.Context, kind, userID string, payload appealPayload) (recipient, message, error) {
	var status, name, zoneName string
	var deadline *time.Time
	var responded bool
	err := d.pool.QueryRow(ctx, `
		SELECT a.status, a.owner_deadline, a.owner_responded_at IS NOT NULL, COALESCE(NULLIF(p.name_ru, ''), p.name), p.time_zone
		FROM ownership_appeals a JOIN auto_service_points p ON p.id = a.auto_service_point_id
		WHERE a.id = $1::uuid
	`, payload.AppealID).Scan(&status, &deadline, &responded, &name, &zoneName)
	if errors.Is(err, pgx.ErrNoRows) {
		return recipient{}, message{}, outbox.Skip("the appeal does not exist")
	}
	if err != nil {
		return recipient{}, message{}, fmt.Errorf("load appeal: %w", err)
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return recipient{}, message{}, fmt.Errorf("unknown service time zone: %w", err)
	}
	account, found, err := d.store.client(ctx, userID)
	if err != nil {
		return recipient{}, message{}, err
	}
	if !found {
		return recipient{}, message{}, outbox.Skip("the account is not active")
	}
	person := recipient{Phone: account.Phone, SMS: account.SMSChanges, Quiet: account.Quiet, Zone: zone}
	membership, isMember, err := d.store.member(ctx, payload.PointID, userID)
	if err != nil {
		return recipient{}, message{}, err
	}
	if isMember {
		person.ChatID = membership.ChatID
	}
	isOwner := isMember && membership.Role == "owner"

	full, short := cut(name, 80), cut(name, 30)
	if payload.Deadline != nil {
		switch {
		case status != "sent" && status != "under_review":
			return recipient{}, message{}, outbox.Skip("the appeal is decided")
		case responded:
			return recipient{}, message{}, outbox.Skip("the owner has answered")
		case deadline == nil || !deadline.Equal(*payload.Deadline):
			return recipient{}, message{}, outbox.Skip("the owner was asked again")
		case !d.now().Before(*deadline):
			return recipient{}, message{}, outbox.Skip("the deadline has passed")
		case !isOwner:
			return recipient{}, message{}, outbox.Skip("the person does not own the service any more")
		}
		// The owner may lose the card, so the optional settings do not apply.
		person.SMS, person.UrgentAt = true, *deadline
		text := message{
			Title: "Другой человек заявил, что это его сервис",
			Body:  lines(full, "Ответьте до "+longTime(*deadline, zone)+", иначе решение примут без вас."),
			Short: short + ": другой человек заявил права на сервис. Ответьте до " + shortTime(*deadline, zone),
			Path:  "/cabinet?point_id=" + payload.PointID,
		}
		if kind == appealReminder {
			text.Title = "Скоро закончится срок ответа"
			text.Body = lines(full, "Другой человек заявил, что это его сервис.", "Ответьте до "+longTime(*deadline, zone)+", иначе решение примут без вас.")
			text.Short = short + ": вы не ответили на обращение о правах на сервис. Срок до " + shortTime(*deadline, zone)
		}
		return person, text, nil
	}

	switch kind {
	case AppealApproved:
		if !isOwner {
			return recipient{}, message{}, outbox.Skip("the person does not own the service any more")
		}
		return person, message{
			Title: "Теперь вы владелец сервиса", Body: full,
			Short: "Теперь вы владелец сервиса " + short, Path: "/cabinet?point_id=" + payload.PointID,
		}, nil
	case AppealDeclined:
		return person, message{
			Title: "Обращение отклонено", Body: lines(full, "Причина указана на сайте."),
			Short: short + ": обращение отклонено. Причина на сайте", Path: "/cabinet/appeals",
		}, nil
	case AppealOwnershipLost:
		if isOwner {
			return recipient{}, message{}, outbox.Skip("the person owns the service again")
		}
		return person, message{
			Title: "Сервис передан другому владельцу", Body: lines(full, "Если это ошибка, отправьте своё обращение."),
			Short: short + ": сервис передан другому владельцу. Если это ошибка, отправьте обращение", Path: "/cabinet/appeals/new?point=" + payload.PointID,
		}, nil
	default:
		return recipient{}, message{}, outbox.Permanent(errors.New("unknown appeal event"))
	}
}
