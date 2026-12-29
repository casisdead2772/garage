package bookings

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
)

var (
	// bookingRoles handle bookings of their service point.
	bookingRoles = []string{"owner", "manager", "staff"}
	// scheduleRoles also change the hours in which clients can book.
	scheduleRoles = []string{"owner", "manager"}
)

// requirePointRole checks active membership of this service point. A stranger
// gets the same answer as for a missing point.
func requirePointRole(ctx context.Context, db dbQuerier, pointID, userID string, allowed []string) error {
	var role string
	err := db.QueryRow(ctx, `
		SELECT role FROM auto_service_point_memberships
		WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid AND status = 'active'
	`, pointID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("Auto service point not found")
	}
	if err != nil {
		return fmt.Errorf("check service point membership: %w", err)
	}
	if !slices.Contains(allowed, role) {
		return forbidden("Your role in this service does not allow this action")
	}
	return nil
}

// recordScope limits a booking or a request to one side of it. The condition
// is a part of the query, so a record of somebody else is never even loaded.
type recordScope struct {
	column string
	id     string
}

func clientScope(userID string) recordScope { return recordScope{column: "client_id", id: userID} }

func pointScope(pointID string) recordScope {
	return recordScope{column: "auto_service_point_id", id: pointID}
}
