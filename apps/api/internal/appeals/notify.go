package appeals

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/notifications"
)

// notifyOwners asks every current owner to answer. The deadline is a part of
// the key, so a repeated question to a new owner is a new message.
func notifyOwners(ctx context.Context, tx pgx.Tx, appealID, pointID string, deadline time.Time) error {
	rows, err := tx.Query(ctx, `
		SELECT m.user_id::text, COALESCE(NULLIF(s.name_ru, ''), s.name), s.time_zone
		FROM auto_service_point_memberships m JOIN auto_service_points s ON s.id = m.auto_service_point_id
		WHERE s.id = $1::uuid AND m.role = 'owner' AND m.status = 'active'
	`, pointID)
	if err != nil {
		return fmt.Errorf("find owners to ask: %w", err)
	}
	type owner struct{ UserID, PointName, TimeZone string }
	owners, err := pgx.CollectRows(rows, pgx.RowToStructByPos[owner])
	if err != nil {
		return fmt.Errorf("read owners to ask: %w", err)
	}
	for _, item := range owners {
		location, err := time.LoadLocation(item.TimeZone)
		if err != nil {
			return fmt.Errorf("unknown service time zone: %w", err)
		}
		if err := notifications.AddInApp(ctx, tx, notifications.InApp{
			UserID: item.UserID, PointID: pointID, Kind: notifications.AppealOwnerAsked,
			Title: "Другой человек заявил, что это его сервис",
			Body:  fmt.Sprintf("%s. Ответьте до %s, иначе решение примут без вас.", item.PointName, deadline.In(location).Format("02.01.2006 15:04")),
			Link:  "/cabinet?point_id=" + pointID,
			Key:   fmt.Sprintf("appeal:%s:asked:%d", appealID, deadline.Unix()),
		}); err != nil {
			return err
		}
	}
	return notifications.AddAppealQuestion(ctx, tx, appealID, pointID, deadline)
}

// notifyDecision tells the applicant and the owners who lost the service.
func notifyDecision(ctx context.Context, tx pgx.Tx, appealID, pointID, applicantID, status, comment string, previousOwners []string) error {
	var name string
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(NULLIF(name_ru, ''), name) FROM auto_service_points WHERE id = $1::uuid
	`, pointID).Scan(&name); err != nil {
		return fmt.Errorf("load service name: %w", err)
	}
	item := notifications.InApp{
		UserID: applicantID, Kind: "appeal." + status, Key: "appeal:" + appealID + ":" + status,
		Title: "Обращение отклонено: " + name, Body: comment, Link: "/cabinet/appeals",
	}
	if status == "approved" {
		item.Title, item.Link = "Теперь вы владелец: "+name, "/cabinet?point_id="+pointID
	}
	if err := notifications.AddInApp(ctx, tx, item); err != nil {
		return err
	}
	if err := notifications.AddAppealDecision(ctx, tx, item.Kind, appealID, pointID, applicantID); err != nil {
		return err
	}
	for _, userID := range previousOwners {
		// They are not members any more, so the message is not tied to the service.
		if err := notifications.AddInApp(ctx, tx, notifications.InApp{
			UserID: userID, Kind: notifications.AppealOwnershipLost, Key: "appeal:" + appealID + ":lost",
			Title: "Сервис передан другому владельцу: " + name,
			Body:  "Так решил администратор по обращению с документами. Если это ошибка, отправьте своё обращение.",
			Link:  "/cabinet/appeals/new?point=" + pointID,
		}); err != nil {
			return err
		}
		if err := notifications.AddAppealDecision(ctx, tx, notifications.AppealOwnershipLost, appealID, pointID, userID); err != nil {
			return err
		}
	}
	return nil
}
