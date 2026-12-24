// Package members manages who has access to a service point: the member list,
// invitations by phone number and the access history.
package members

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/notifications"
)

// Events of service_point_access_history.
const (
	EventCreated           = "created"
	EventClaimedByPhone    = "claimed_by_phone"
	EventClaimApproved     = "claim_approved"
	EventInvited           = "invited"
	EventInvitationRevoked = "invitation_revoked"
	EventJoined            = "joined"
	EventRoleChanged       = "role_changed"
	EventRemoved           = "removed"
	EventLeft              = "left"
	EventOwnershipReceived = "ownership_received"
	EventOwnershipLost     = "ownership_lost"
)

// Record adds one line to the access history. userID is the person whose access
// changed; it is empty for an invitation of a number without an account.
func Record(ctx context.Context, tx pgx.Tx, pointID, event, userID, actorID, role string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO service_point_access_history (auto_service_point_id, event, user_id, actor_id, role)
		VALUES ($1::uuid, $2, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid, $5)
	`, pointID, event, userID, actorID, role)
	if err != nil {
		return fmt.Errorf("record service access change: %w", err)
	}
	return nil
}

// ClaimPoint is the only way a card becomes claimed. It makes the user an active
// owner and requires a reason: an approved claim of this user, saved earlier in
// the same transaction, or that the user created the card. A created card stays
// unverified. The caller must have checked that ownership may change.
func ClaimPoint(ctx context.Context, tx pgx.Tx, pointID, userID, actorID, event string) error {
	if err := LockPoint(ctx, tx, pointID); err != nil {
		return err
	}
	var approved, created bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
				SELECT 1 FROM claim_requests
				WHERE auto_service_point_id = s.id AND requester_id = $2::uuid AND status = 'approved'
			),
			COALESCE(s.created_by = $2::uuid, false)
		FROM auto_service_points s WHERE s.id = $1::uuid
	`, pointID, userID).Scan(&approved, &created); err != nil {
		return fmt.Errorf("check the reason of ownership: %w", err)
	}
	if !approved && !(created && event == EventCreated) {
		return fmt.Errorf("claim service point %s: no approved claim of the new owner", pointID)
	}
	if err := grantOwner(ctx, tx, pointID, userID, actorID, event); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE auto_service_points SET claim_status = 'claimed',
			verification_status = CASE WHEN $2 THEN 'verified' ELSE verification_status END, updated_at = now()
		WHERE id = $1::uuid
	`, pointID, approved); err != nil {
		return fmt.Errorf("mark service point claimed: %w", err)
	}
	return nil
}

// Suspend ends the access of a member and everything that depends on it. The
// caller must hold the lock on the point and record the event.
func Suspend(ctx context.Context, tx pgx.Tx, pointID, userID string) error {
	if _, err := tx.Exec(ctx, `
		UPDATE auto_service_point_memberships SET status = 'suspended', updated_at = now()
		WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid
	`, pointID, userID); err != nil {
		return fmt.Errorf("suspend service member: %w", err)
	}
	return notifications.DisconnectMember(ctx, tx, pointID, userID)
}

func grantOwner(ctx context.Context, tx pgx.Tx, pointID, userID, actorID, event string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
		VALUES ($1::uuid, $2::uuid, 'owner')
		ON CONFLICT (auto_service_point_id, user_id) DO UPDATE SET
			role = 'owner', status = 'active', updated_at = now()
	`, pointID, userID)
	if err != nil {
		return fmt.Errorf("grant service ownership: %w", err)
	}
	return Record(ctx, tx, pointID, event, userID, actorID, "owner")
}

// HasOwner reports whether the point has at least one active owner.
func HasOwner(ctx context.Context, tx pgx.Tx, pointID string) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM auto_service_point_memberships
			WHERE auto_service_point_id = $1::uuid AND role = 'owner' AND status = 'active'
		)
	`, pointID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check service owner: %w", err)
	}
	return exists, nil
}
