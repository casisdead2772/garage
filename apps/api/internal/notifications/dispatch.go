// Package notifications turns outbox events into messages for the two sides of
// a visit: in-app notifications, Telegram for the service and SMS.
//
// An event is first expanded into one in-app notification and one delivery per
// person and channel. A delivery is an outbox event of its own, so every
// channel is retried separately. Right before sending a delivery checks again
// that the message is still true and that the person may receive it.
package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/messaging"
	"pasat/apps/api/internal/outbox"
)

// Events added by the scheduler and by the dispatcher itself.
const (
	visitReminder   = "visit.reminder"
	serviceMorning  = "service.morning"
	deliverSMS      = "deliver.sms"
	deliverTelegram = "deliver.telegram"
)

// lateChange is how long after the start a change is still worth a message.
const lateChange = 3 * time.Hour

const (
	audienceClient  = "client"
	audienceService = "service"
)

var visitEvents = []string{
	outbox.BookingCreated, outbox.BookingMoved, outbox.BookingCancelled, outbox.BookingExtended,
	outbox.RequestCreated, outbox.RequestConfirmed, outbox.RequestRejected, outbox.RequestProposed,
	outbox.RequestAccepted, outbox.RequestMoved, outbox.RequestCancelled,
}

// morningPayload names a list, not its contents: the list is made when it is sent.
type morningPayload struct {
	PointID string `json:"point_id"`
	Date    string `json:"date"`
}

// delivery holds identifiers only; the text is written from current data.
type delivery struct {
	Kind     string          `json:"kind"`
	Audience string          `json:"audience"`
	UserID   string          `json:"user_id"`
	Visit    *outbox.Visit   `json:"visit,omitempty"`
	Morning  *morningPayload `json:"morning,omitempty"`
	Appeal   *appealPayload  `json:"appeal,omitempty"`

	Invitation *invitationPayload `json:"invitation,omitempty"`
	Report     *reportPayload     `json:"report,omitempty"`
	// Maintenance is the key of the due state that is reported.
	Maintenance string `json:"maintenance,omitempty"`
	ReminderID  string `json:"reminder_id,omitempty"`
}

type Options struct {
	SMS      messaging.Sender    // nil when no SMS may be sent
	Telegram *messaging.Telegram // nil when it is not configured
	// PublicURL is the address of the web site without a trailing slash.
	PublicURL string
	// Location is the zone of maintenance dates, which belong to no service.
	Location *time.Location
}

// Dispatcher sends notifications in the background.
type Dispatcher struct {
	store     store
	pool      *pgxpool.Pool
	options   Options
	decisions *bookings.Decisions
	logger    *slog.Logger
	now       func() time.Time
}

func NewDispatcher(pool *pgxpool.Pool, options Options, logger *slog.Logger) *Dispatcher {
	if options.Location == nil {
		options.Location = time.UTC
	}
	return &Dispatcher{
		store: store{pool}, pool: pool, options: options,
		decisions: bookings.NewDecisions(pool), logger: logger, now: time.Now,
	}
}

// lanes keep a slow channel from delaying the others.
func (d *Dispatcher) lanes() []outbox.Lane {
	events := slices.Concat([]string{visitReminder, serviceMorning, outbox.MaintenanceDue, serviceInvited, reportReady}, visitEvents, appealEvents)
	return []outbox.Lane{
		{Name: "events", Types: events, Workers: 1, Handle: d.expand},
		{Name: "telegram", Types: []string{deliverTelegram}, Workers: 2, Handle: d.deliverTelegram},
		{Name: "sms", Types: []string{deliverSMS}, Workers: 2, Handle: d.deliverSMS},
	}
}

func (d *Dispatcher) expand(ctx context.Context, event outbox.Event) error {
	switch event.Type {
	case serviceMorning:
		return d.expandMorning(ctx, event)
	case outbox.MaintenanceDue:
		return d.expandMaintenance(ctx, event)
	case serviceInvited:
		return d.expandInvitation(ctx, event)
	case reportReady:
		return d.expandReport(ctx, event)
	}
	if slices.Contains(appealEvents, event.Type) {
		return d.expandAppeal(ctx, event)
	}
	var payload outbox.Visit
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return outbox.Permanent(errors.New("unreadable visit payload"))
	}
	v, found, err := d.store.visit(ctx, payload.Record, payload.RecordID)
	if err != nil {
		return err
	}
	if !found {
		return outbox.Skip("the visit does not exist")
	}
	if event.Type == visitReminder {
		if reason := staleReminder(payload, v, d.now()); reason != "" {
			return outbox.Skip(reason)
		}
		return d.notifyClient(ctx, event, payload, reminderText(v, d.now()))
	}
	// The other side learns about the change. The client also gets a
	// confirmation of what they have just sent.
	created := event.Type == outbox.BookingCreated || event.Type == outbox.RequestCreated
	if payload.ByClient {
		if err := d.notifyService(ctx, event, payload, serviceText(event.Type, payload, v)); err != nil {
			return err
		}
	}
	if !payload.ByClient || created {
		return d.notifyClient(ctx, event, payload, clientText(event.Type, payload, v))
	}
	return nil
}

func (d *Dispatcher) notifyClient(ctx context.Context, event outbox.Event, payload outbox.Visit, text message) error {
	if err := d.store.addNotification(ctx, payload.ClientID, "", event.Type, event.Key+":client", text); err != nil {
		return err
	}
	person, found, err := d.store.client(ctx, payload.ClientID)
	if err != nil || !found {
		return err
	}
	channel := person.channel(event.Type, d.options.Telegram != nil)
	if channel == "" {
		return nil
	}
	return d.enqueue(ctx, event, channel, delivery{Kind: event.Type, Audience: audienceClient, UserID: payload.ClientID, Visit: &payload})
}

// channel prefers Telegram, which the driver has connected on purpose.
func (c client) channel(kind string, telegram bool) string {
	switch {
	case kind == outbox.BookingCreated || kind == outbox.RequestCreated:
		return "" // they are looking at the result right now
	case telegram && c.ChatID != nil:
		return deliverTelegram
	case c.wantsSMS(kind):
		return deliverSMS
	default:
		return ""
	}
}

func (c client) wantsSMS(kind string) bool {
	switch kind {
	case visitReminder:
		return c.SMSReminders
	case outbox.BookingCreated, outbox.RequestCreated:
		return false // they are looking at the result right now
	default:
		return c.SMSChanges
	}
}

func (d *Dispatcher) notifyService(ctx context.Context, event outbox.Event, payload outbox.Visit, text message) error {
	members, err := d.store.members(ctx, payload.PointID, "")
	if err != nil {
		return err
	}
	for _, person := range members {
		if !person.wants(event.Type) {
			continue
		}
		if err := d.store.addNotification(ctx, person.UserID, payload.PointID, event.Type, event.Key+":service", text); err != nil {
			return err
		}
		item := delivery{Kind: event.Type, Audience: audienceService, UserID: person.UserID, Visit: &payload}
		channel := person.channel(d.options.Telegram != nil)
		if channel == "" {
			continue
		}
		if err := d.enqueue(ctx, event, channel, item); err != nil {
			return err
		}
	}
	return nil
}

func (m member) wants(kind string) bool {
	switch kind {
	case serviceMorning:
		return m.Settings.MorningList
	case outbox.BookingCreated, outbox.RequestCreated:
		return m.Settings.NewBookings
	default:
		return m.Settings.Changes
	}
}

// channel prefers Telegram; SMS costs money and is only for those without it.
func (m member) channel(telegram bool) string {
	switch {
	case telegram && m.ChatID != nil:
		return deliverTelegram
	case m.Settings.SMS:
		return deliverSMS
	default:
		return ""
	}
}

func (d *Dispatcher) expandMorning(ctx context.Context, event outbox.Event) error {
	var payload morningPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return outbox.Permanent(errors.New("unreadable morning list payload"))
	}
	text, _, err := d.morning(ctx, payload)
	if err != nil {
		return err
	}
	members, err := d.store.members(ctx, payload.PointID, "")
	if err != nil {
		return err
	}
	for _, person := range members {
		if !person.wants(serviceMorning) {
			continue
		}
		if err := d.store.addNotification(ctx, person.UserID, payload.PointID, serviceMorning, event.Key, text); err != nil {
			return err
		}
		if d.options.Telegram == nil || person.ChatID == nil {
			continue
		}
		item := delivery{Kind: serviceMorning, Audience: audienceService, UserID: person.UserID, Morning: &payload}
		if err := d.enqueue(ctx, event, deliverTelegram, item); err != nil {
			return err
		}
	}
	return nil
}

// morning makes the list from the visits confirmed at this moment.
func (d *Dispatcher) morning(ctx context.Context, payload morningPayload) (message, *time.Location, error) {
	items, err := d.store.visitsOfDay(ctx, payload.PointID, payload.Date)
	if err != nil {
		return message{}, nil, err
	}
	if len(items) == 0 {
		return message{}, nil, outbox.Skip("no visits on this day")
	}
	local := d.now().In(items[0].Zone)
	if local.Format(time.DateOnly) != payload.Date || local.Hour() >= morningUntilHour {
		return message{}, nil, outbox.Skip("the morning is over")
	}
	return morningText(items), items[0].Zone, nil
}

func (d *Dispatcher) enqueue(ctx context.Context, event outbox.Event, channel string, item delivery) error {
	aggregateType, aggregateID := "user", item.UserID
	if aggregateID == "" { // invited, but without an account yet
		aggregateType, aggregateID = "service_point_invitation", item.Invitation.InvitationID
	}
	return d.store.add(ctx, outbox.NewEvent{
		Type: channel, AggregateType: aggregateType, AggregateID: aggregateID,
		Key:     channel + ":" + item.Audience + ":" + item.UserID + ":" + event.Key,
		Payload: item,
	})
}

func (d *Dispatcher) deliverSMS(ctx context.Context, event outbox.Event) error {
	if d.options.SMS == nil {
		return outbox.Skip("sms is not configured")
	}
	item, err := readDelivery(event)
	if err != nil {
		return err
	}
	var phone string
	var text message
	purpose := messaging.PurposeVisit
	if item.Visit != nil {
		phone, text, err = d.visitSMS(ctx, item)
	} else {
		purpose = messaging.PurposeNotice
		phone, text, err = d.noticeSMS(ctx, item)
	}
	if err != nil {
		return err
	}
	return deliveryResult(d.options.SMS.Send(ctx, messaging.Message{
		To: phone, Text: text.Short + ". " + d.options.PublicURL + text.Path, Purpose: purpose,
	}))
}

func (d *Dispatcher) visitSMS(ctx context.Context, item delivery) (string, message, error) {
	phone, quiet := "", quietHours{}
	if item.Audience == audienceService {
		person, found, err := d.store.member(ctx, item.Visit.PointID, item.UserID)
		if err != nil {
			return "", message{}, err
		}
		if !found || !person.wants(item.Kind) || person.channel(d.options.Telegram != nil) != deliverSMS {
			return "", message{}, outbox.Skip("the member does not receive this by sms")
		}
		phone, quiet = person.Phone, person.Quiet
	} else {
		person, found, err := d.store.client(ctx, item.UserID)
		if err != nil {
			return "", message{}, err
		}
		if !found || !person.wantsSMS(item.Kind) {
			return "", message{}, outbox.Skip("the client does not receive this by sms")
		}
		phone, quiet = person.Phone, person.Quiet
	}
	text, _, err := d.visitMessage(ctx, item, quiet)
	return phone, text, err
}

func (d *Dispatcher) deliverTelegram(ctx context.Context, event outbox.Event) error {
	if d.options.Telegram == nil {
		return outbox.Skip("telegram is not configured")
	}
	item, err := readDelivery(event)
	if err != nil {
		return err
	}
	if item.Appeal != nil || item.Invitation != nil || item.Report != nil || item.Maintenance != "" {
		return d.noticeTelegram(ctx, event, item)
	}
	if item.Visit != nil && item.Audience == audienceClient {
		return d.clientTelegram(ctx, event, item)
	}
	pointID := ""
	switch {
	case item.Visit != nil:
		pointID = item.Visit.PointID
	case item.Morning != nil:
		pointID = item.Morning.PointID
	default:
		return outbox.Permanent(errors.New("telegram delivery without a subject"))
	}
	person, found, err := d.store.member(ctx, pointID, item.UserID)
	if err != nil {
		return err
	}
	if !found || !person.wants(item.Kind) {
		return outbox.Skip("the member does not receive this")
	}
	if person.ChatID == nil {
		return d.withoutTelegram(ctx, event, item)
	}

	var text message
	var rows [][]messaging.Button
	if item.Morning != nil {
		var zone *time.Location
		if text, zone, err = d.morning(ctx, *item.Morning); err != nil {
			return err
		}
		if end := person.Quiet.until(d.now(), zone); !end.IsZero() {
			return outbox.Postpone(end)
		}
	} else {
		var v visit
		if text, v, err = d.visitMessage(ctx, item, person.Quiet); err != nil {
			return err
		}
		rows = decisionButtons(v)
	}
	return d.sendTelegram(ctx, event, item, *person.ChatID, text, rows, messaging.PurposeVisit)
}

func (d *Dispatcher) clientTelegram(ctx context.Context, event outbox.Event, item delivery) error {
	person, found, err := d.store.client(ctx, item.UserID)
	if err != nil {
		return err
	}
	if !found {
		return outbox.Skip("the account is not active")
	}
	if person.ChatID == nil {
		return d.withoutTelegram(ctx, event, item)
	}
	text, _, err := d.visitMessage(ctx, item, person.Quiet)
	if err != nil {
		return err
	}
	return d.sendTelegram(ctx, event, item, *person.ChatID, text, nil, messaging.PurposeVisit)
}

func (d *Dispatcher) sendTelegram(ctx context.Context, event outbox.Event, item delivery, chatID int64, text message, rows [][]messaging.Button, purpose messaging.Purpose) error {
	full := lines(text.Title, text.Body)
	link := d.options.PublicURL + text.Path
	if telegramAcceptsLink(d.options.PublicURL) {
		label := "Открыть в кабинете"
		if len(rows) > 0 {
			label = "Другое время"
		} else if item.Audience == audienceClient {
			label = "Открыть на сайте"
		}
		if text.BookPath != "" {
			rows = append(rows, []messaging.Button{{Text: "Записаться", URL: d.options.PublicURL + text.BookPath}})
		}
		rows = append(rows, []messaging.Button{{Text: label, URL: link}})
	} else {
		full = lines(full, link)
	}
	err := d.options.Telegram.SendButtons(ctx, messaging.Message{
		To: strconv.FormatInt(chatID, 10), Text: full, Purpose: purpose,
	}, rows)
	var refused *messaging.DeliveryError
	if errors.As(err, &refused) && refused.RecipientGone {
		if _, err := d.store.disconnectChat(ctx, chatID); err != nil {
			return err
		}
		return d.withoutTelegram(ctx, event, item)
	}
	return deliveryResult(err)
}

// withoutTelegram passes the message to SMS when the chat has disappeared after
// the event was expanded; the SMS delivery checks the settings itself.
func (d *Dispatcher) withoutTelegram(ctx context.Context, event outbox.Event, item delivery) error {
	if item.Morning == nil {
		if err := d.enqueue(ctx, event, deliverSMS, item); err != nil {
			return err
		}
	}
	return outbox.Skip("telegram is not connected")
}

// visitMessage writes the text of a visit delivery, or tells the queue to drop
// or to postpone it.
func (d *Dispatcher) visitMessage(ctx context.Context, item delivery, quiet quietHours) (message, visit, error) {
	payload := *item.Visit
	v, found, err := d.store.visit(ctx, payload.Record, payload.RecordID)
	if err != nil {
		return message{}, visit{}, err
	}
	if !found {
		return message{}, visit{}, outbox.Skip("the visit does not exist")
	}
	now := d.now()
	change := item.Kind != visitReminder
	if change {
		// A newer change has its own message; this one would only mislead.
		if v.Version != payload.Version {
			return message{}, visit{}, outbox.Skip("the visit has changed since")
		}
		// The car is at the service while its day of return changes.
		if item.Kind != outbox.BookingExtended && now.After(payload.StartsAt.Add(lateChange)) {
			return message{}, visit{}, outbox.Skip("the visit is in the past")
		}
	} else if reason := staleReminder(payload, v, now); reason != "" {
		return message{}, visit{}, outbox.Skip(reason)
	}
	visitAt := payload.StartsAt
	if payload.PreviousStartsAt != nil && payload.PreviousStartsAt.Before(visitAt) && payload.PreviousStartsAt.After(now) {
		visitAt = *payload.PreviousStartsAt // the time that somebody still keeps free
	}
	if end := quiet.quietUntil(now, v.Zone, change, visitAt); !end.IsZero() {
		if !change && !end.Before(payload.StartsAt) {
			return message{}, visit{}, outbox.Skip("the visit starts before the quiet hours end")
		}
		return message{}, visit{}, outbox.Postpone(end)
	}
	switch {
	case !change:
		return reminderText(v, now), v, nil
	case item.Audience == audienceService:
		return serviceText(item.Kind, payload, v), v, nil
	default:
		return clientText(item.Kind, payload, v), v, nil
	}
}

// staleReminder explains why a reminder is not true any more.
func staleReminder(payload outbox.Visit, v visit, now time.Time) string {
	switch {
	case v.Status != "confirmed":
		return "the visit is not confirmed any more"
	case !v.StartsAt.Equal(payload.StartsAt):
		return "the visit has moved"
	case !now.Before(v.StartsAt):
		return "the visit has started"
	default:
		return ""
	}
}

func readDelivery(event outbox.Event) (delivery, error) {
	var item delivery
	if err := json.Unmarshal(event.Payload, &item); err != nil {
		return delivery{}, outbox.Permanent(errors.New("unreadable delivery payload"))
	}
	return item, nil
}

func deliveryResult(err error) error {
	var refused *messaging.DeliveryError
	switch {
	case err == nil:
		return nil
	case !errors.As(err, &refused):
		return fmt.Errorf("send message: %w", err)
	case refused.Permanent:
		return outbox.Permanent(refused)
	default:
		return outbox.RetryAfter(refused, refused.RetryAfter)
	}
}
