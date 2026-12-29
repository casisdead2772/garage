package members

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/notifications"
)

const (
	maxPendingInvitations = 50
	hourlyInvitationLimit = 30
)

var (
	errPointNotFound = echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	errOwnerOnly     = echo.NewHTTPError(http.StatusForbidden, "Only the owner manages access")
	errLastOwner     = echo.NewHTTPError(http.StatusConflict, "The last owner cannot be removed")
	errNoMember      = echo.NewHTTPError(http.StatusNotFound, "Member not found")
)

type service struct {
	pool *pgxpool.Pool
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Role returns the active role of the user at the point, or "" without access.
func Role(ctx context.Context, db querier, pointID, userID string) (string, error) {
	var role string
	err := db.QueryRow(ctx, `
		SELECT role FROM auto_service_point_memberships
		WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid AND status = 'active'
	`, pointID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("load service role: %w", err)
	}
	return role, nil
}

// RequireOwner hides the point from strangers (404) and refuses other members (403).
func RequireOwner(ctx context.Context, db querier, pointID, userID string) error {
	role, err := Role(ctx, db, pointID, userID)
	switch {
	case err != nil:
		return err
	case role == "":
		return errPointNotFound
	case role != "owner":
		return errOwnerOnly
	}
	return nil
}

// LockPoint serialises changes of access to one point. Every change of owners
// takes this lock first, so "is there another owner" stays true until commit.
func LockPoint(ctx context.Context, tx pgx.Tx, pointID string) error {
	var id string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM auto_service_points WHERE id = $1::uuid FOR UPDATE
	`, pointID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return errPointNotFound
	}
	if err != nil {
		return fmt.Errorf("lock service point: %w", err)
	}
	return nil
}

func (s *service) inLockedPoint(ctx context.Context, pointID string, change func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin access change: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := LockPoint(ctx, tx, pointID); err != nil {
		return err
	}
	if err := change(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit access change: %w", err)
	}
	return nil
}

func (s *service) summary(ctx context.Context, userID string) (points, invitations int, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM auto_service_point_memberships WHERE user_id = $1::uuid AND status = 'active'),
			(SELECT count(*) FROM service_point_invitations i JOIN users u ON u.phone = i.phone
				WHERE u.id = $1::uuid AND i.status = 'pending')
	`, userID).Scan(&points, &invitations)
	if err != nil {
		return 0, 0, fmt.Errorf("load service summary: %w", err)
	}
	return points, invitations, nil
}

func (s *service) list(ctx context.Context, pointID, userID string) (accessList, error) {
	if err := RequireOwner(ctx, s.pool, pointID, userID); err != nil {
		return accessList{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT u.id::text, u.phone, u.display_name, m.role, u.id = $2::uuid, m.created_at
		FROM auto_service_point_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.auto_service_point_id = $1::uuid AND m.status = 'active'
		ORDER BY array_position(ARRAY['owner', 'manager', 'staff'], m.role), m.created_at, u.id
	`, pointID, userID)
	if err != nil {
		return accessList{}, fmt.Errorf("list service members: %w", err)
	}
	list := accessList{}
	list.Members, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Member])
	if err != nil {
		return accessList{}, fmt.Errorf("scan service members: %w", err)
	}
	rows, err = s.pool.Query(ctx, `
		SELECT id::text, phone, role, created_at FROM service_point_invitations
		WHERE auto_service_point_id = $1::uuid AND status = 'pending' ORDER BY created_at, id
	`, pointID)
	if err != nil {
		return accessList{}, fmt.Errorf("list service invitations: %w", err)
	}
	list.Invitations, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Invitation])
	if err != nil {
		return accessList{}, fmt.Errorf("scan service invitations: %w", err)
	}
	return list, nil
}

// invite never says whether the number has an account: anyone can create a
// service, so a different answer would let strangers check phone numbers.
func (s *service) invite(ctx context.Context, pointID, ownerID, phone, role string) (createdInvitation, error) {
	var invitation createdInvitation
	err := s.inLockedPoint(ctx, pointID, func(tx pgx.Tx) error {
		if err := RequireOwner(ctx, tx, pointID, ownerID); err != nil {
			return err
		}
		var alreadyMember bool
		var pending, recent int
		if err := tx.QueryRow(ctx, `
			SELECT
				EXISTS (
					SELECT 1 FROM auto_service_point_memberships m JOIN users u ON u.id = m.user_id
					WHERE m.auto_service_point_id = $1::uuid AND m.status = 'active' AND u.phone = $2
				),
				(SELECT count(*) FROM service_point_invitations
					WHERE auto_service_point_id = $1::uuid AND status = 'pending' AND phone <> $2),
				(SELECT count(*) FROM service_point_invitations
					WHERE auto_service_point_id = $1::uuid AND created_at > now() - interval '1 hour')
		`, pointID, phone).Scan(&alreadyMember, &pending, &recent); err != nil {
			return fmt.Errorf("check service invitation: %w", err)
		}
		if alreadyMember {
			return echo.NewHTTPError(http.StatusConflict, "This person already has access")
		}
		if pending >= maxPendingInvitations || recent >= hourlyInvitationLimit {
			return echo.NewHTTPError(http.StatusTooManyRequests, "Too many invitations")
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO service_point_invitations (auto_service_point_id, phone, role, invited_by)
			VALUES ($1::uuid, $2, $3, $4::uuid)
			ON CONFLICT (auto_service_point_id, phone) WHERE status = 'pending'
				DO UPDATE SET role = EXCLUDED.role, invited_by = EXCLUDED.invited_by
			RETURNING id::text, phone, role, created_at
		`, pointID, phone, role, ownerID).Scan(
			&invitation.ID, &invitation.Phone, &invitation.Role, &invitation.CreatedAt,
		); err != nil {
			return fmt.Errorf("create service invitation: %w", err)
		}
		var err error
		if invitation.MessageSent, err = notifications.AddInvitation(ctx, tx, invitation.ID, pointID, phone); err != nil {
			return err
		}
		return Record(ctx, tx, pointID, EventInvited, "", ownerID, role)
	})
	return invitation, err
}

func (s *service) revokeInvitation(ctx context.Context, pointID, ownerID, invitationID string) error {
	return s.inLockedPoint(ctx, pointID, func(tx pgx.Tx) error {
		if err := RequireOwner(ctx, tx, pointID, ownerID); err != nil {
			return err
		}
		var role string
		err := tx.QueryRow(ctx, `
			UPDATE service_point_invitations SET status = 'revoked', resolved_at = now()
			WHERE id = $1::uuid AND auto_service_point_id = $2::uuid AND status = 'pending'
			RETURNING role
		`, invitationID, pointID).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "Invitation not found")
		}
		if err != nil {
			return fmt.Errorf("revoke service invitation: %w", err)
		}
		return Record(ctx, tx, pointID, EventInvitationRevoked, "", ownerID, role)
	})
}

func (s *service) changeRole(ctx context.Context, pointID, ownerID, memberID, role string) error {
	return s.inLockedPoint(ctx, pointID, func(tx pgx.Tx) error {
		if err := RequireOwner(ctx, tx, pointID, ownerID); err != nil {
			return err
		}
		current, err := Role(ctx, tx, pointID, memberID)
		if err != nil {
			return err
		}
		if current == "" {
			return errNoMember
		}
		if current == role {
			return nil
		}
		if current == "owner" {
			if err := requireAnotherOwner(ctx, tx, pointID, memberID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE auto_service_point_memberships SET role = $3, updated_at = now()
			WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid
		`, pointID, memberID, role); err != nil {
			return fmt.Errorf("change service role: %w", err)
		}
		return Record(ctx, tx, pointID, EventRoleChanged, memberID, ownerID, role)
	})
}

// remove is allowed to the owner, and to every member for themselves.
func (s *service) remove(ctx context.Context, pointID, actorID, memberID string) error {
	return s.inLockedPoint(ctx, pointID, func(tx pgx.Tx) error {
		event := EventLeft
		if memberID != actorID {
			event = EventRemoved
			if err := RequireOwner(ctx, tx, pointID, actorID); err != nil {
				return err
			}
		}
		current, err := Role(ctx, tx, pointID, memberID)
		if err != nil {
			return err
		}
		if current == "" {
			if memberID == actorID {
				return errPointNotFound
			}
			return errNoMember
		}
		if current == "owner" {
			if err := requireAnotherOwner(ctx, tx, pointID, memberID); err != nil {
				return err
			}
		}
		if err := Suspend(ctx, tx, pointID, memberID); err != nil {
			return err
		}
		return Record(ctx, tx, pointID, event, memberID, actorID, current)
	})
}

func requireAnotherOwner(ctx context.Context, tx pgx.Tx, pointID, userID string) error {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM auto_service_point_memberships
			WHERE auto_service_point_id = $1::uuid AND user_id <> $2::uuid
				AND role = 'owner' AND status = 'active'
		)
	`, pointID, userID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check other owners: %w", err)
	}
	if !exists {
		return errLastOwner
	}
	return nil
}

// ActivateInvitations turns invitations of the user's own verified number into
// memberships. It runs when the cabinet is opened, so sign-in needs no hook.
// It never lowers or changes access that is already active.
func ActivateInvitations(ctx context.Context, pool *pgxpool.Pool, userID string) error {
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT i.auto_service_point_id::text
		FROM service_point_invitations i JOIN users u ON u.phone = i.phone
		WHERE u.id = $1::uuid AND i.status = 'pending' ORDER BY 1
	`, userID)
	if err != nil {
		return fmt.Errorf("find service invitations: %w", err)
	}
	pointIDs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("scan service invitations: %w", err)
	}
	s := &service{pool: pool}
	for _, pointID := range pointIDs {
		if err := s.activate(ctx, pointID, userID); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) activate(ctx context.Context, pointID, userID string) error {
	return s.inLockedPoint(ctx, pointID, func(tx pgx.Tx) error {
		var role string
		// The invitation may have been revoked while this waited for the lock.
		err := tx.QueryRow(ctx, `
			UPDATE service_point_invitations i
			SET status = 'accepted', accepted_by = u.id, resolved_at = now()
			FROM users u
			WHERE u.id = $2::uuid AND i.phone = u.phone
				AND i.auto_service_point_id = $1::uuid AND i.status = 'pending'
			RETURNING i.role
		`, pointID, userID).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("accept service invitation: %w", err)
		}
		result, err := tx.Exec(ctx, `
			INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
			VALUES ($1::uuid, $2::uuid, $3)
			ON CONFLICT (auto_service_point_id, user_id) DO UPDATE SET
				role = EXCLUDED.role, status = 'active', updated_at = now()
			WHERE auto_service_point_memberships.status <> 'active'
		`, pointID, userID, role)
		if err != nil {
			return fmt.Errorf("join service by invitation: %w", err)
		}
		if result.RowsAffected() == 0 {
			return nil
		}
		return Record(ctx, tx, pointID, EventJoined, userID, userID, role)
	})
}
