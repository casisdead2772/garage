package notifications

import (
	"context"
	"errors"
	"time"

	"pasat/apps/api/internal/messaging"
	"pasat/apps/api/internal/outbox"
)

// recipient is a person who gets a notice: a message that is not about a visit.
type recipient struct {
	Phone  string
	ChatID *int64
	// SMS tells whether the person may be reached by SMS.
	SMS   bool
	Quiet quietHours
	Zone  *time.Location
	// UrgentAt is the moment that quiet hours must not make the person miss.
	UrgentAt time.Time
}

// quietUntil returns the zero time when the message may be sent.
func (r recipient) quietUntil(now time.Time) time.Time {
	return r.Quiet.quietUntil(now, r.Zone, !r.UrgentAt.IsZero(), r.UrgentAt)
}

func (r recipient) channel(telegram bool) string {
	switch {
	case telegram && r.ChatID != nil:
		return deliverTelegram
	case r.SMS:
		return deliverSMS
	default:
		return ""
	}
}

// notice loads the person and writes the text from current data, or tells the
// queue to drop the message.
func (d *Dispatcher) notice(ctx context.Context, item delivery) (recipient, message, error) {
	switch {
	case item.Appeal != nil:
		return d.appealNotice(ctx, item.Kind, item.UserID, *item.Appeal)
	case item.Invitation != nil:
		person, text, err := d.invitationNotice(ctx, *item.Invitation)
		return person.recipient, text, err
	case item.Report != nil:
		_, person, text, err := d.reportNotice(ctx, *item.Report)
		return person, text, err
	case item.Maintenance != "":
		return d.maintenanceNotice(ctx, item)
	default:
		return recipient{}, message{}, outbox.Permanent(errors.New("delivery without a subject"))
	}
}

func (d *Dispatcher) enqueueNotice(ctx context.Context, event outbox.Event, person recipient, item delivery) error {
	channel := person.channel(d.options.Telegram != nil)
	if channel == "" {
		return nil
	}
	return d.enqueue(ctx, event, channel, item)
}

func (d *Dispatcher) noticeSMS(ctx context.Context, item delivery) (string, message, error) {
	person, text, err := d.notice(ctx, item)
	if err != nil {
		return "", message{}, err
	}
	if !person.SMS {
		return "", message{}, outbox.Skip("the person does not receive this by sms")
	}
	if end := person.quietUntil(d.now()); !end.IsZero() {
		return "", message{}, outbox.Postpone(end)
	}
	return person.Phone, text, nil
}

func (d *Dispatcher) noticeTelegram(ctx context.Context, event outbox.Event, item delivery) error {
	person, text, err := d.notice(ctx, item)
	if err != nil {
		return err
	}
	if person.ChatID == nil {
		return d.withoutTelegram(ctx, event, item)
	}
	if end := person.quietUntil(d.now()); !end.IsZero() {
		return outbox.Postpone(end)
	}
	return d.sendTelegram(ctx, event, item, *person.ChatID, text, nil, messaging.PurposeNotice)
}
