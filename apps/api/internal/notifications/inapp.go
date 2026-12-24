package notifications

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// InApp is a message on the site that a domain package writes itself. For other
// channels it adds an outbox event as well, for example AddAppealQuestion.
type InApp struct {
	UserID string
	// PointID hides the message once the person leaves the service. Leave it
	// empty for a message to somebody who is not a member.
	PointID string
	Kind    string
	Title   string
	Body    string
	Link    string // a path of the web site
	// Key makes the message unique for the person.
	Key string
}

// AddInApp stores a message in the transaction of the change it describes.
func AddInApp(ctx context.Context, tx pgx.Tx, item InApp) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO notifications (user_id, auto_service_point_id, kind, title, body, link, deduplication_key)
		VALUES ($1::uuid, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, deduplication_key) DO NOTHING
	`, item.UserID, item.PointID, item.Kind, item.Title, item.Body, item.Link, item.Key); err != nil {
		return fmt.Errorf("store in-app notification: %w", err)
	}
	return nil
}
