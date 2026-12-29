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

const serviceInvited = "service.invited"

// Anyone can create a service and invite any number, so the messages are
// limited. Beyond a limit the invitation works as usual, only without a message.
const (
	dailyInvitesPerPoint       = 20
	dailyInvitesPerPointNumber = 1
	weeklyInvitesPerNumber     = 3
)

type invitationPayload struct {
	InvitationID string `json:"invitation_id"`
}

// AddInvitation sends a message to the invited number unless a limit is
// reached. Call it in the transaction that creates the invitation, with the
// service point locked. A repeated invitation that is still pending sends nothing.
// It reports whether a message will be sent.
func AddInvitation(ctx context.Context, tx pgx.Tx, invitationID, pointID, phone string) (bool, error) {
	// Other services may invite the same number at this moment.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('invitation-message:' || $1, 0))`, phone); err != nil {
		return false, fmt.Errorf("lock invitation limit: %w", err)
	}
	var byPoint, byPointNumber, byNumber int
	if err := tx.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE i.auto_service_point_id = $1::uuid AND e.created_at > now() - interval '1 day'),
			count(*) FILTER (WHERE i.auto_service_point_id = $1::uuid AND i.phone = $2 AND e.created_at > now() - interval '1 day'),
			count(*) FILTER (WHERE i.phone = $2)
		FROM service_point_invitations i
		JOIN outbox_events e ON e.deduplication_key = $3 || i.id::text
		WHERE (i.auto_service_point_id = $1::uuid OR i.phone = $2) AND e.created_at > now() - interval '7 days'
	`, pointID, phone, invitationKey("")).Scan(&byPoint, &byPointNumber, &byNumber); err != nil {
		return false, fmt.Errorf("count invitation messages: %w", err)
	}
	if byPoint >= dailyInvitesPerPoint || byPointNumber >= dailyInvitesPerPointNumber || byNumber >= weeklyInvitesPerNumber {
		return false, nil
	}
	return outbox.Add(ctx, tx, outbox.NewEvent{
		Type: serviceInvited, AggregateType: "service_point_invitation", AggregateID: invitationID,
		Key: invitationKey(invitationID), Payload: invitationPayload{InvitationID: invitationID},
	})
}

func invitationKey(invitationID string) string { return "invitation:" + invitationID }

func (d *Dispatcher) expandInvitation(ctx context.Context, event outbox.Event) error {
	var payload invitationPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return outbox.Permanent(errors.New("unreadable invitation payload"))
	}
	person, text, err := d.invitationNotice(ctx, payload)
	if err != nil {
		return err
	}
	// The name is shown only on the site. It is written by whoever created the
	// service, so in an SMS it could carry an advertisement or a false link.
	if person.UserID != "" {
		inApp := text
		inApp.Body = lines(person.PointName, text.Body)
		if err := d.store.addNotification(ctx, person.UserID, "", event.Type, event.Key, inApp); err != nil {
			return err
		}
	}
	return d.enqueueNotice(ctx, event, person.recipient, delivery{
		Kind: event.Type, Audience: "invited", UserID: person.UserID, Invitation: &payload,
	})
}

type invited struct {
	recipient
	UserID    string // empty for a number without an account
	PointName string
}

// invitationNotice prefers any Telegram chat that the person has connected as a
// member of another service.
func (d *Dispatcher) invitationNotice(ctx context.Context, payload invitationPayload) (invited, message, error) {
	var person invited
	var status, name, zoneName string
	err := d.pool.QueryRow(ctx, `
		SELECT i.status, i.phone, COALESCE(NULLIF(p.name_ru, ''), p.name), p.time_zone,
			COALESCE(u.id::text, ''),
			(SELECT t.chat_id FROM telegram_connections t
				JOIN auto_service_point_memberships m
					ON m.auto_service_point_id = t.auto_service_point_id AND m.user_id = t.user_id AND m.status = 'active'
				WHERE t.user_id = u.id ORDER BY t.created_at DESC LIMIT 1)
		FROM service_point_invitations i
		JOIN auto_service_points p ON p.id = i.auto_service_point_id
		LEFT JOIN users u ON u.phone = i.phone
		WHERE i.id = $1::uuid
	`, payload.InvitationID).Scan(&status, &person.Phone, &name, &zoneName, &person.UserID, &person.ChatID)
	if errors.Is(err, pgx.ErrNoRows) {
		return invited{}, message{}, outbox.Skip("the invitation does not exist")
	}
	if err != nil {
		return invited{}, message{}, fmt.Errorf("load invitation: %w", err)
	}
	if status != "pending" {
		return invited{}, message{}, outbox.Skip("the invitation is not pending any more")
	}
	if person.Zone, err = time.LoadLocation(zoneName); err != nil {
		return invited{}, message{}, fmt.Errorf("unknown service time zone: %w", err)
	}
	person.PointName = cut(name, 80)
	person.SMS, person.Quiet = true, defaultQuietHours
	if person.UserID != "" {
		account, found, err := d.store.client(ctx, person.UserID)
		if err != nil {
			return invited{}, message{}, err
		}
		if !found {
			return invited{}, message{}, outbox.Skip("the account is not active")
		}
		person.SMS, person.Quiet = account.SMSChanges, account.Quiet
	}
	return person, message{
		Title: "Вас пригласили работать в автосервисе", Body: "Откройте кабинет, чтобы получить доступ.",
		Short: "Вас пригласили работать в автосервисе. Войдите по этому номеру", Path: "/cabinet",
	}, nil
}
