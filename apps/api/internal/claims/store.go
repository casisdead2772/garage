package claims

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type store struct {
	pool *pgxpool.Pool
}

func newStore(pool *pgxpool.Pool) *store {
	return &store{pool: pool}
}

func (s *store) lockClaimPoint(ctx context.Context, tx pgx.Tx, pointID string) (string, error) {
	var claimStatus string
	err := tx.QueryRow(ctx, `
		SELECT claim_status FROM auto_service_points
		WHERE id = $1::uuid AND is_active FOR UPDATE
	`, pointID).Scan(&claimStatus)
	return claimStatus, err
}

func (s *store) hasActiveMembership(ctx context.Context, tx pgx.Tx, pointID, userID string) (bool, error) {
	var membershipID string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM auto_service_point_memberships
		WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid AND status = 'active'
	`, pointID, userID).Scan(&membershipID)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return false, err
}

func (s *store) insertClaim(ctx context.Context, tx pgx.Tx, pointID, requesterID, verificationMethod, comment string) (string, error) {
	var claimID string
	err := tx.QueryRow(ctx, `
		INSERT INTO claim_requests (
			auto_service_point_id, requester_id, verification_method, requester_comment
		) VALUES ($1::uuid, $2::uuid, $3, $4) RETURNING id::text
	`, pointID, requesterID, verificationMethod, comment).Scan(&claimID)
	return claimID, err
}

func (s *store) markPointClaimPending(ctx context.Context, tx pgx.Tx, pointID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_points SET claim_status = 'pending', updated_at = now()
		WHERE id = $1::uuid AND claim_status = 'unclaimed'
	`, pointID)
	return err
}

func (s *store) countClaims(ctx context.Context, status string) (int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM claim_requests WHERE status = $1`, status).Scan(&total); err != nil {
		return 0, fmt.Errorf("count claims: %w", err)
	}
	return total, nil
}

func (s *store) listClaims(ctx context.Context, status string, limit int) ([]Claim, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id::text, c.auto_service_point_id::text,
			COALESCE(NULLIF(s.name_ru, ''), s.name), c.requester_id::text, u.phone,
			c.verification_method, c.status, c.requester_comment, c.decision_comment,
			COALESCE(c.reviewer_id::text, ''), c.decided_at, c.version, c.created_at, c.updated_at
		FROM claim_requests c
		JOIN auto_service_points s ON s.id = c.auto_service_point_id
		JOIN users u ON u.id = c.requester_id
		WHERE c.status = $1
		ORDER BY c.created_at, c.id LIMIT $2
	`, status, limit)
	if err != nil {
		return nil, fmt.Errorf("list claims: %w", err)
	}
	defer rows.Close()

	items := make([]Claim, 0, limit)
	for rows.Next() {
		claim, err := scanClaim(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("scan claim: %w", err)
		}
		items = append(items, claim)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate claims: %w", err)
	}
	return items, nil
}

type lockedClaim struct {
	pointID     string
	requesterID string
	status      string
	version     int
}

func (s *store) lockClaimDecision(ctx context.Context, tx pgx.Tx, claimID string) (lockedClaim, error) {
	var claim lockedClaim
	err := tx.QueryRow(ctx, `
		SELECT auto_service_point_id::text, requester_id::text, status, version
		FROM claim_requests WHERE id = $1::uuid FOR UPDATE
	`, claimID).Scan(&claim.pointID, &claim.requesterID, &claim.status, &claim.version)
	return claim, err
}

func (s *store) lockPointForClaimDecision(ctx context.Context, tx pgx.Tx, pointID string) (string, error) {
	var claimStatus string
	err := tx.QueryRow(ctx, `
		SELECT claim_status FROM auto_service_points WHERE id = $1::uuid FOR UPDATE
	`, pointID).Scan(&claimStatus)
	return claimStatus, err
}

func (s *store) saveClaimDecision(ctx context.Context, tx pgx.Tx, claimID, decision, comment, reviewerID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE claim_requests SET status = $2, decision_comment = $3,
			reviewer_id = $4::uuid, decided_at = now(), version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, claimID, decision, comment, reviewerID)
	return err
}

func (s *store) assignClaimOwner(ctx context.Context, tx pgx.Tx, pointID, requesterID string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role)
		VALUES ($1::uuid, $2::uuid, 'owner')
		ON CONFLICT (auto_service_point_id, user_id) DO UPDATE SET
			role = 'owner', status = 'active', updated_at = now()
	`, pointID, requesterID)
	return err
}

func (s *store) markPointClaimed(ctx context.Context, tx pgx.Tx, pointID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_points SET claim_status = 'claimed', verification_status = 'verified', updated_at = now()
		WHERE id = $1::uuid
	`, pointID)
	return err
}

func (s *store) releaseRejectedClaimPoint(ctx context.Context, tx pgx.Tx, pointID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE auto_service_points s SET claim_status = 'unclaimed', updated_at = now()
		WHERE s.id = $1::uuid AND s.claim_status = 'pending'
			AND NOT EXISTS (
				SELECT 1 FROM claim_requests c
				WHERE c.auto_service_point_id = s.id AND c.status = 'pending'
			)
	`, pointID)
	return err
}

func (s *store) loadClaim(ctx context.Context, tx pgx.Tx, claimID string) (Claim, error) {
	return scanClaim(tx.QueryRow(ctx, `
		SELECT c.id::text, c.auto_service_point_id::text,
			COALESCE(NULLIF(s.name_ru, ''), s.name), c.requester_id::text, u.phone,
			c.verification_method, c.status, c.requester_comment, c.decision_comment,
			COALESCE(c.reviewer_id::text, ''), c.decided_at, c.version, c.created_at, c.updated_at
		FROM claim_requests c
		JOIN auto_service_points s ON s.id = c.auto_service_point_id
		JOIN users u ON u.id = c.requester_id
		WHERE c.id = $1::uuid
	`, claimID).Scan)
}

func scanClaim(scan func(dest ...any) error) (Claim, error) {
	var claim Claim
	err := scan(
		&claim.ID, &claim.AutoServicePointID, &claim.PointName, &claim.RequesterID,
		&claim.RequesterPhone, &claim.VerificationMethod, &claim.Status,
		&claim.RequesterComment, &claim.DecisionComment, &claim.ReviewerID,
		&claim.DecidedAt, &claim.Version, &claim.CreatedAt, &claim.UpdatedAt,
	)
	return claim, err
}

func (s *store) insertHistory(ctx context.Context, tx pgx.Tx, claimID, actorID string, fromStatus *string, toStatus, reason string, version int) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO claim_request_status_history (
			claim_request_id, actor_id, from_status, to_status, reason, version
		) VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6)
	`, claimID, actorID, fromStatus, toStatus, reason, version)
	if err != nil {
		return fmt.Errorf("insert claim history: %w", err)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
