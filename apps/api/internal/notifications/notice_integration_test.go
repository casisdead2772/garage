package notifications

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const applicantPosition = "Директор Секретный"

func (e *testEnv) inTx(change func(ctx context.Context, tx pgx.Tx) error) {
	e.t.Helper()
	if err := pgx.BeginFunc(context.Background(), e.pool, func(tx pgx.Tx) error { return change(context.Background(), tx) }); err != nil {
		e.t.Fatal(err)
	}
}

// appeal creates an open appeal and asks the owners.
func (e *testEnv) appeal(applicant person, deadline time.Time) string {
	e.t.Helper()
	id := e.scalar(`INSERT INTO ownership_appeals (auto_service_point_id, applicant_id, applicant_position, comment, owner_deadline)
		VALUES ($1::uuid, $2::uuid, $3, 'Договор аренды во вложении', $4) RETURNING id::text`, e.pointID, applicant.id, applicantPosition, deadline)
	e.t.Cleanup(func() { e.exec(`DELETE FROM ownership_appeals WHERE id = $1::uuid`, id) })
	e.inTx(func(ctx context.Context, tx pgx.Tx) error { return AddAppealQuestion(ctx, tx, id, e.pointID, deadline) })
	return id
}

func (e *testEnv) scanAppeals() {
	e.t.Helper()
	if err := e.d.scheduleAppealReminders(context.Background()); err != nil {
		e.t.Fatal(err)
	}
	e.drain()
}

func TestOwnerIsAskedAndRemindedAboutAppeal(t *testing.T) {
	e := newTestEnv(t)
	noon := e.d.now()
	owner, partner, applicant := e.person("owner"), e.person("owner"), e.person("")
	e.person("manager")
	e.connect(partner, 2002)
	// The optional settings must not hide a dispute over the card.
	for _, who := range []person{owner, partner} {
		e.exec(`INSERT INTO service_notification_settings (auto_service_point_id, user_id, new_bookings, changes, morning_list, sms)
			VALUES ($1::uuid, $2::uuid, false, false, false, false)`, e.pointID, who.id)
		e.exec(`INSERT INTO notification_preferences (user_id, sms_changes) VALUES ($1::uuid, false)`, who.id)
	}
	deadline := noon.Add(72 * time.Hour)
	e.appeal(applicant, deadline)
	e.drain()
	sms, calls := e.fake.take()
	if len(sms) != 1 || !strings.HasPrefix(sms[0], owner.phone+"|") || !strings.Contains(sms[0], deadline.Format("02.01 в 15:04")) {
		t.Fatalf("question by sms: %q", sms)
	}
	if len(calls) != 1 || calls[0].Body.ChatID != 2002 || !strings.Contains(calls[0].Body.Text, "12:00") || len(calls[0].Body.Markup.Rows) != 1 {
		t.Fatalf("question in telegram: %+v", calls)
	}
	for _, text := range []string{sms[0], calls[0].Body.Text} {
		if strings.Contains(text, "Секретный") || strings.Contains(text, applicant.phone) || strings.Contains(text, "Договор") {
			t.Fatalf("the message names the applicant or the documents: %q", text)
		}
	}

	e.setNow(noon.Add(47 * time.Hour))
	e.scanAppeals()
	if sms, calls := e.fake.take(); len(sms)+len(calls) != 0 {
		t.Fatalf("reminded too early: %q %+v", sms, calls)
	}
	e.setNow(noon.Add(48*time.Hour + time.Minute))
	e.scanAppeals()
	e.scanAppeals()
	if sms, calls := e.fake.take(); len(sms) != 1 || len(calls) != 1 || !strings.Contains(sms[0], "вы не ответили") {
		t.Fatalf("one reminder for each owner expected: %q %+v", sms, calls)
	}
	if count := e.scalar(`SELECT count(*)::text FROM notifications WHERE user_id = $1::uuid AND kind = $2`, owner.id, appealReminder); count != "1" {
		t.Fatalf("in-app reminders = %s", count)
	}
}

func TestStaleAppealMessagesAreNotSent(t *testing.T) {
	for name, change := range map[string]string{
		"answered":    `UPDATE ownership_appeals SET owner_response = 'Это мой сервис', owner_responded_by = applicant_id, owner_responded_at = now() WHERE id = $1::uuid`,
		"decided":     `UPDATE ownership_appeals SET status = 'declined', reviewer_id = applicant_id, decided_at = now(), decision_comment = 'нет' WHERE id = $1::uuid`,
		"asked again": `UPDATE ownership_appeals SET owner_deadline = owner_deadline + interval '1 second' WHERE id = $1::uuid`,
		"new owner":   `UPDATE auto_service_point_memberships SET status = 'suspended' WHERE auto_service_point_id = (SELECT auto_service_point_id FROM ownership_appeals WHERE id = $1::uuid)`,
	} {
		t.Run(name, func(t *testing.T) {
			e := newTestEnv(t)
			owner := e.person("owner")
			id := e.appeal(e.person(""), e.d.now().Add(20*time.Hour))
			if err := e.d.scheduleAppealReminders(context.Background()); err != nil {
				t.Fatal(err)
			}
			// Both messages are already waiting for a channel when the state changes.
			e.fake.smsStatus = 500
			e.drain()
			if waiting := e.scalar(`SELECT count(*)::text FROM outbox_events WHERE event_type = 'deliver.sms' AND status = 'pending'`); waiting != "2" {
				t.Fatalf("waiting messages = %s", waiting)
			}
			e.exec(change, id)
			e.fake.smsStatus = 200
			e.exec(`UPDATE outbox_events SET available_at = now() WHERE status = 'pending'`)
			e.drain()
			if sms, _ := e.fake.take(); len(sms) != 0 {
				t.Fatalf("stale messages to %s: %q", owner.phone, sms)
			}
		})
	}
}

func TestAppealQuietHours(t *testing.T) {
	e := newTestEnv(t)
	e.person("owner")
	midnight := e.day
	e.setNow(midnight)
	e.appeal(e.person(""), midnight.Add(72*time.Hour))
	e.drain()
	if sms, _ := e.fake.take(); len(sms) != 0 {
		t.Fatalf("woke the owner up: %q", sms)
	}
	// An answer due in the morning cannot wait for the end of the night.
	e.appeal(e.person(""), midnight.Add(9*time.Hour))
	e.drain()
	if sms, _ := e.fake.take(); len(sms) != 1 {
		t.Fatalf("urgent question: %q", sms)
	}
}

func TestAppealDecisionsReachBothSides(t *testing.T) {
	e := newTestEnv(t)
	applicant, previous, silent := e.person("owner"), e.person(""), e.person("")
	e.exec(`INSERT INTO notification_preferences (user_id, sms_changes) VALUES ($1::uuid, false)`, silent.id)
	id := e.appeal(applicant, e.d.now().Add(time.Hour))
	e.exec(`DELETE FROM outbox_events`)
	e.inTx(func(ctx context.Context, tx pgx.Tx) error {
		for user, kind := range map[string]string{applicant.id: AppealApproved, previous.id: AppealOwnershipLost, silent.id: AppealDeclined} {
			if err := AddAppealDecision(ctx, tx, kind, id, e.pointID, user); err != nil {
				return err
			}
		}
		return nil
	})
	e.drain()
	sms, _ := e.fake.take()
	all := strings.Join(sms, "\n")
	if len(sms) != 2 || !strings.Contains(all, applicant.phone+"|Теперь вы владелец") || !strings.Contains(all, previous.phone+"|Сервис Тест: сервис передан") {
		t.Fatalf("decisions: %q", sms)
	}
}

func (e *testEnv) invite(pointID, phone string) string {
	e.t.Helper()
	var id string
	e.inTx(func(ctx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO service_point_invitations (auto_service_point_id, phone, role) VALUES ($1::uuid, $2, 'staff')
			RETURNING id::text`, pointID, phone).Scan(&id); err != nil {
			return err
		}
		_, err := AddInvitation(ctx, tx, id, pointID, phone)
		return err
	})
	return id
}

func (e *testEnv) revoke(id string) {
	e.t.Helper()
	e.exec(`UPDATE service_point_invitations SET status = 'revoked', resolved_at = now() WHERE id = $1::uuid`, id)
}

func TestInvitationMessages(t *testing.T) {
	e := newTestEnv(t)
	// The name is chosen by the inviting side and must not reach a stranger.
	e.exec(`UPDATE auto_service_points SET name = 'Приз на evil.example' WHERE id = $1::uuid`, e.pointID)
	stranger := "+48699000111"
	known, connected := e.person(""), e.person("")
	other := e.scalar(`INSERT INTO auto_service_points (name, category, location) VALUES ('Другой', 'car_repair', ST_SetSRID(ST_MakePoint(21, 52), 4326)::geography) RETURNING id::text`)
	t.Cleanup(func() { e.exec(`DELETE FROM auto_service_points WHERE id = $1::uuid`, other) })
	e.exec(`INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role) VALUES ($1::uuid, $2::uuid, 'staff')`, other, connected.id)
	e.exec(`INSERT INTO telegram_connections (auto_service_point_id, user_id, chat_id) VALUES ($1::uuid, $2::uuid, 3003)`, other, connected.id)

	for _, phone := range []string{stranger, known.phone, connected.phone} {
		e.invite(e.pointID, phone)
	}
	e.drain()
	sms, calls := e.fake.take()
	if len(sms) != 2 || len(calls) != 1 || calls[0].Body.ChatID != 3003 {
		t.Fatalf("sms %q, telegram %+v", sms, calls)
	}
	for _, text := range append(sms, calls[0].Body.Text) {
		if strings.Contains(text, "evil") || !strings.Contains(text, "https://garage.example/cabinet") && calls[0].Body.Markup.Rows == nil {
			t.Fatalf("unexpected invitation: %q", text)
		}
	}
	if count := e.scalar(`SELECT count(*)::text FROM notifications WHERE user_id = $1::uuid AND kind = $2`, known.id, serviceInvited); count != "1" {
		t.Fatalf("in-app invitations = %s", count)
	}

	// Revoked before it was sent.
	e.revoke(e.invite(e.pointID, "+48699000222"))
	e.drain()
	if sms, _ := e.fake.take(); len(sms) != 0 {
		t.Fatalf("revoked invitation was sent: %q", sms)
	}
}

func TestInvitationLimits(t *testing.T) {
	e := newTestEnv(t)
	events := func() string {
		return e.scalar(`SELECT count(*)::text FROM outbox_events WHERE event_type = $1`, serviceInvited)
	}
	phone := "+48699000333"
	for range 3 {
		e.revoke(e.invite(e.pointID, phone))
	}
	if events() != "1" {
		t.Fatalf("one service sent %s messages to one number in a day", events())
	}
	for index := range 4 {
		point := e.scalar(`INSERT INTO auto_service_points (name, category, location) VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(21, 52), 4326)::geography) RETURNING id::text`, fmt.Sprint("Спам ", index))
		t.Cleanup(func() { e.exec(`DELETE FROM auto_service_points WHERE id = $1::uuid`, point) })
		e.invite(point, phone)
	}
	if events() != fmt.Sprint(weeklyInvitesPerNumber) {
		t.Fatalf("all services sent %s messages to one number", events())
	}
	for index := range dailyInvitesPerPoint + 5 {
		e.invite(e.pointID, fmt.Sprintf("+4869900%04d", 4000+index))
	}
	if got := e.scalar(`SELECT count(*)::text FROM outbox_events e JOIN service_point_invitations i ON i.id = e.aggregate_id
		WHERE i.auto_service_point_id = $1::uuid`, e.pointID); got != fmt.Sprint(dailyInvitesPerPoint) {
		t.Fatalf("one service sent %s messages in a day", got)
	}
}
