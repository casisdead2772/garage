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

// reportReady tells the driver that the service has sent or corrected a report.
const reportReady = "report.ready"

type reportPayload struct {
	ReportID string `json:"report_id"`
	Version  int    `json:"version"`
	// Corrected is false for the first version that was sent.
	Corrected bool `json:"corrected,omitempty"`
}

// AddReportReady adds the message to the transaction that sends the report.
func AddReportReady(ctx context.Context, tx pgx.Tx, reportID string, version int, corrected bool) error {
	_, err := outbox.Add(ctx, tx, outbox.NewEvent{
		Type: reportReady, AggregateType: "work_order", AggregateID: reportID,
		Key:     fmt.Sprintf("report:%s:v%d", reportID, version),
		Payload: reportPayload{ReportID: reportID, Version: version, Corrected: corrected},
	})
	return err
}

func (d *Dispatcher) expandReport(ctx context.Context, event outbox.Event) error {
	var payload reportPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return outbox.Permanent(errors.New("unreadable report payload"))
	}
	userID, person, text, err := d.reportNotice(ctx, payload)
	if err != nil {
		return err
	}
	if err := d.store.addNotification(ctx, userID, "", event.Type, event.Key, text); err != nil {
		return err
	}
	return d.enqueueNotice(ctx, event, person, delivery{Kind: event.Type, Audience: audienceClient, UserID: userID, Report: &payload})
}

// reportNotice finds the driver by the account or, without a booking, by the
// phone. A phone without an account gets nothing: the report waits on the site.
func (d *Dispatcher) reportNotice(ctx context.Context, payload reportPayload) (string, recipient, message, error) {
	var userID, name, vehicle, zoneName string
	var version int
	err := d.pool.QueryRow(ctx, `
		SELECT COALESCE(u.id::text, ''), o.version, COALESCE(NULLIF(p.name_ru, ''), p.name), o.vehicle_description, p.time_zone
		FROM work_orders o
		JOIN auto_service_points p ON p.id = o.auto_service_point_id
		LEFT JOIN users u ON u.id = o.client_id OR o.client_id IS NULL AND u.phone = o.customer_phone
		WHERE o.id = $1::uuid AND o.status = 'completed'
	`, payload.ReportID).Scan(&userID, &version, &name, &vehicle, &zoneName)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", recipient{}, message{}, outbox.Skip("the report does not exist")
	case err != nil:
		return "", recipient{}, message{}, fmt.Errorf("load report: %w", err)
	case version != payload.Version:
		return "", recipient{}, message{}, outbox.Skip("the report was corrected again")
	case userID == "":
		return "", recipient{}, message{}, outbox.Skip("the customer has no account")
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return "", recipient{}, message{}, fmt.Errorf("unknown service time zone: %w", err)
	}
	account, found, err := d.store.client(ctx, userID)
	if err != nil {
		return "", recipient{}, message{}, err
	}
	if !found {
		return "", recipient{}, message{}, outbox.Skip("the account is not active")
	}
	title, hint := "Отчёт о работе готов", "Проверьте работы и добавьте их в гараж."
	if payload.Corrected {
		title, hint = "Сервис исправил отчёт", "Проверьте изменения и обновите запись в гараже."
	}
	return userID, recipient{Phone: account.Phone, ChatID: account.ChatID, SMS: account.SMSChanges, Quiet: account.Quiet, Zone: zone}, message{
		Title: title, Body: lines(cut(name, 80), cut(vehicle, 80), hint),
		Short: cut(name, 30) + ": " + map[bool]string{false: "отчёт о работе готов", true: "отчёт исправлен"}[payload.Corrected],
		Path:  "/bookings/reports/" + payload.ReportID,
	}, nil
}
