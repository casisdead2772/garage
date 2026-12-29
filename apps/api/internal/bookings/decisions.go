package bookings

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Decisions lets another channel, such as a Telegram button, answer a request
// with exactly the checks of the cabinet: active membership, role and version.
// Errors are echo HTTP errors, as in the cabinet.
type Decisions struct {
	service *service
}

func NewDecisions(pool *pgxpool.Pool) *Decisions {
	return &Decisions{service: newService(pool)}
}

// Confirm accepts the time the client asked for.
func (d *Decisions) Confirm(ctx context.Context, userID, pointID, requestID string, version int) error {
	_, err := d.service.ConfirmRequest(ctx, userID, pointID, requestID, confirmRequestInput{Version: version})
	return asHTTPError(err)
}

func (d *Decisions) Reject(ctx context.Context, userID, pointID, requestID string, version int) error {
	_, err := d.service.DecideRequest(ctx, userID, pointID, requestID, "rejected", requestDecisionInput{Version: version})
	return asHTTPError(err)
}
