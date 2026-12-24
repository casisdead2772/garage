package appeals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/logging"
	"pasat/apps/api/internal/members"
)

const (
	ownerAnswerTime   = 3 * 24 * time.Hour
	maxOpenAppeals    = 3
	maxDailyAppeals   = 5
	documentRetention = 90 * 24 * time.Hour
)

var (
	errAppealNotFound = echo.NewHTTPError(http.StatusNotFound, "Appeal not found")
	errAppealChanged  = echo.NewHTTPError(http.StatusConflict, "Appeal was already changed; refresh and try again")
	errOwnerNotHeard  = echo.NewHTTPError(http.StatusConflict, "The current owner still has time to answer")
)

// newOwnerDeadline has the precision of the database, because messages about
// the deadline compare it with the stored one.
func newOwnerDeadline() time.Time {
	return time.Now().Add(ownerAnswerTime).Truncate(time.Microsecond)
}

type service struct {
	pool      *pgxpool.Pool
	documents documentStorage
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (s *service) checkCreationLimit(ctx context.Context, db querier, userID string) error {
	var open, daily int
	err := db.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE status IN ('sent', 'under_review')),
			count(*) FILTER (WHERE created_at > now() - interval '1 day')
		FROM ownership_appeals WHERE applicant_id = $1::uuid
	`, userID).Scan(&open, &daily)
	if err != nil {
		return fmt.Errorf("count appeals: %w", err)
	}
	if open >= maxOpenAppeals || daily >= maxDailyAppeals {
		return echo.NewHTTPError(http.StatusTooManyRequests, "Too many appeals")
	}
	return nil
}

func (s *service) create(ctx context.Context, userID, pointID, position, comment string, documents []upload) (OwnAppeal, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return OwnAppeal{}, fmt.Errorf("begin appeal: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := members.LockPoint(ctx, tx, pointID); err != nil {
		return OwnAppeal{}, err
	}
	// Parallel requests of one person must not pass the limit together.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('appeal:' || $1, 0))`, userID); err != nil {
		return OwnAppeal{}, fmt.Errorf("lock appeal limit: %w", err)
	}
	if err := s.checkCreationLimit(ctx, tx, userID); err != nil {
		return OwnAppeal{}, err
	}
	role, err := members.Role(ctx, tx, pointID, userID)
	if err != nil {
		return OwnAppeal{}, err
	}
	if role == "owner" {
		return OwnAppeal{}, echo.NewHTTPError(http.StatusConflict, "You already own this service")
	}
	hasOwner, err := members.HasOwner(ctx, tx, pointID)
	if err != nil {
		return OwnAppeal{}, err
	}
	var deadline *time.Time
	if hasOwner {
		value := newOwnerDeadline()
		deadline = &value
	}

	var appealID string
	err = tx.QueryRow(ctx, `
		INSERT INTO ownership_appeals (auto_service_point_id, applicant_id, applicant_position, comment, owner_deadline)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5) RETURNING id::text
	`, pointID, userID, position, comment, deadline).Scan(&appealID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return OwnAppeal{}, echo.NewHTTPError(http.StatusConflict, "An open appeal for this service already exists")
	}
	if err != nil {
		return OwnAppeal{}, fmt.Errorf("create appeal: %w", err)
	}
	if err := record(ctx, tx, appealID, userID, "sent", ""); err != nil {
		return OwnAppeal{}, err
	}
	if hasOwner {
		if err := s.recordQuestion(ctx, tx, appealID, pointID, *deadline); err != nil {
			return OwnAppeal{}, err
		}
	}

	keys := make([]string, 0, len(documents))
	committed := false
	defer func() {
		if !committed {
			_ = s.documents.remove(keys)
		}
	}()
	for _, document := range documents {
		key, err := s.documents.save(document.data)
		if err != nil {
			return OwnAppeal{}, err
		}
		keys = append(keys, key)
		if _, err := tx.Exec(ctx, `
			INSERT INTO ownership_appeal_documents (appeal_id, storage_key, original_filename, content_type, size_bytes, sha256)
			VALUES ($1::uuid, $2, $3, $4, $5, $6)
		`, appealID, key, document.name, document.contentType, len(document.data), checksum(document.data)); err != nil {
			return OwnAppeal{}, fmt.Errorf("save appeal document: %w", err)
		}
	}
	items, err := s.listOwn(ctx, tx, userID, appealID)
	if err != nil {
		return OwnAppeal{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return OwnAppeal{}, fmt.Errorf("commit appeal: %w", err)
	}
	committed = true
	return items[0], nil
}

func record(ctx context.Context, tx pgx.Tx, appealID, actorID, event, comment string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO ownership_appeal_history (appeal_id, actor_id, event, comment)
		VALUES ($1::uuid, NULLIF($2, '')::uuid, $3, $4)
	`, appealID, actorID, event, comment)
	if err != nil {
		return fmt.Errorf("record appeal event: %w", err)
	}
	return nil
}

// listOwn returns all appeals of the person, or one when appealID is given.
func (s *service) listOwn(ctx context.Context, db querier, userID, appealID string) ([]OwnAppeal, error) {
	rows, err := db.Query(ctx, `
		SELECT a.id::text, a.auto_service_point_id::text, COALESCE(NULLIF(s.name_ru, ''), s.name), a.status,
			a.owner_deadline, a.decision_comment, a.decided_at, a.created_at
		FROM ownership_appeals a JOIN auto_service_points s ON s.id = a.auto_service_point_id
		WHERE a.applicant_id = $1::uuid AND ($2 = '' OR a.id::text = $2)
		ORDER BY a.created_at DESC, a.id LIMIT 50
	`, userID, appealID)
	if err != nil {
		return nil, fmt.Errorf("list own appeals: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[OwnAppeal])
	if err != nil {
		return nil, fmt.Errorf("scan own appeals: %w", err)
	}
	return items, nil
}

func (s *service) listForOwner(ctx context.Context, pointID, userID string) ([]OwnerAppeal, error) {
	if err := members.RequireOwner(ctx, s.pool, pointID, userID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, status, owner_deadline, owner_response, created_at
		FROM ownership_appeals
		WHERE auto_service_point_id = $1::uuid AND status IN ('sent', 'under_review')
		ORDER BY created_at, id
	`, pointID)
	if err != nil {
		return nil, fmt.Errorf("list appeals for owner: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[OwnerAppeal])
	if err != nil {
		return nil, fmt.Errorf("scan appeals for owner: %w", err)
	}
	return items, nil
}

func (s *service) respond(ctx context.Context, pointID, appealID, userID, comment string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin owner response: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := members.LockPoint(ctx, tx, pointID); err != nil {
		return err
	}
	if err := members.RequireOwner(ctx, tx, pointID, userID); err != nil {
		return err
	}
	// Answers are accepted until the decision, also after the deadline.
	result, err := tx.Exec(ctx, `
		UPDATE ownership_appeals SET owner_response = $3, owner_responded_by = $4::uuid,
			owner_responded_at = now(), version = version + 1, updated_at = now()
		WHERE id = $1::uuid AND auto_service_point_id = $2::uuid
			AND status IN ('sent', 'under_review') AND owner_responded_at IS NULL
	`, appealID, pointID, comment, userID)
	if err != nil {
		return fmt.Errorf("save owner response: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errAppealChanged
	}
	if err := record(ctx, tx, appealID, userID, "owner_responded", comment); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit owner response: %w", err)
	}
	return nil
}

func (s *service) decide(ctx context.Context, appealID, reviewerID, status, comment string, version int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin appeal decision: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Every path locks the point before the appeal.
	var pointID string
	err = tx.QueryRow(ctx, `
		SELECT auto_service_point_id::text FROM ownership_appeals WHERE id = $1::uuid
	`, appealID).Scan(&pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errAppealNotFound
	}
	if err != nil {
		return fmt.Errorf("find appeal: %w", err)
	}
	if err := members.LockPoint(ctx, tx, pointID); err != nil {
		return err
	}
	var currentStatus, applicantID string
	var currentVersion int
	var deadline, respondedAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT status, applicant_id::text, version, owner_deadline, owner_responded_at
		FROM ownership_appeals WHERE id = $1::uuid FOR UPDATE
	`, appealID).Scan(&currentStatus, &applicantID, &currentVersion, &deadline, &respondedAt); err != nil {
		return fmt.Errorf("lock appeal: %w", err)
	}
	open := currentStatus == "sent" || currentStatus == "under_review"
	if !open || currentVersion != version || currentStatus == status {
		return errAppealChanged
	}

	if status == "approved" {
		hasOwner, err := members.HasOwner(ctx, tx, pointID)
		if err != nil {
			return err
		}
		if hasOwner && deadline == nil {
			// Someone became the owner after the appeal was sent and was never asked.
			if err := s.askOwner(ctx, tx, appealID, pointID); err != nil {
				return err
			}
			if err := tx.Commit(ctx); err != nil {
				return fmt.Errorf("commit question to owner: %w", err)
			}
			return errOwnerNotHeard
		}
		if hasOwner && respondedAt == nil && time.Now().Before(*deadline) {
			return errOwnerNotHeard
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE ownership_appeals SET status = $2, reviewer_id = $3::uuid,
			decision_comment = CASE WHEN $2 = 'under_review' THEN decision_comment ELSE $4 END,
			decided_at = CASE WHEN $2 = 'under_review' THEN NULL ELSE now() END,
			version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, appealID, status, reviewerID, comment); err != nil {
		return fmt.Errorf("save appeal decision: %w", err)
	}
	if err := record(ctx, tx, appealID, reviewerID, status, comment); err != nil {
		return err
	}
	var previousOwners []string
	if status == "approved" {
		if previousOwners, err = s.transferOwnership(ctx, tx, pointID, applicantID, reviewerID, comment); err != nil {
			return err
		}
	}
	if status != "under_review" {
		if err := notifyDecision(ctx, tx, appealID, pointID, applicantID, status, comment, previousOwners); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit appeal decision: %w", err)
	}
	return nil
}

func (s *service) askOwner(ctx context.Context, tx pgx.Tx, appealID, pointID string) error {
	deadline := newOwnerDeadline()
	if _, err := tx.Exec(ctx, `
		UPDATE ownership_appeals SET owner_deadline = $2, version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, appealID, deadline); err != nil {
		return fmt.Errorf("ask owner about appeal: %w", err)
	}
	return s.recordQuestion(ctx, tx, appealID, pointID, deadline)
}

func (s *service) recordQuestion(ctx context.Context, tx pgx.Tx, appealID, pointID string, deadline time.Time) error {
	if err := record(ctx, tx, appealID, "", "owner_asked", ""); err != nil {
		return err
	}
	return notifyOwners(ctx, tx, appealID, pointID, deadline)
}

// transferOwnership replaces all owners with the applicant. The point is locked.
// Managers and staff stay: the work of the service must not stop, and the new
// owner can remove them. Pending invitations of the old owner are cancelled.
// It returns the previous owners.
func (s *service) transferOwnership(ctx context.Context, tx pgx.Tx, pointID, newOwnerID, reviewerID, comment string) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT user_id::text FROM auto_service_point_memberships
		WHERE auto_service_point_id = $1::uuid AND role = 'owner' AND status = 'active' AND user_id <> $2::uuid
		ORDER BY 1
	`, pointID, newOwnerID)
	if err != nil {
		return nil, fmt.Errorf("find previous owners: %w", err)
	}
	previous, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read previous owners: %w", err)
	}
	for _, userID := range previous {
		if err := members.Suspend(ctx, tx, pointID, userID); err != nil {
			return nil, err
		}
		if err := members.Record(ctx, tx, pointID, members.EventOwnershipLost, userID, reviewerID, "owner"); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE service_point_invitations SET status = 'revoked', resolved_at = now()
		WHERE auto_service_point_id = $1::uuid AND status = 'pending'
	`, pointID); err != nil {
		return nil, fmt.Errorf("revoke invitations of previous owner: %w", err)
	}

	// The approved claim explains the claimed status, as for the other methods.
	var claimID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO claim_requests (
			auto_service_point_id, requester_id, verification_method, status, decision_comment, reviewer_id, decided_at
		) VALUES ($1::uuid, $2::uuid, 'document', 'approved', $3, $4::uuid, now()) RETURNING id::text
	`, pointID, newOwnerID, comment, reviewerID).Scan(&claimID); err != nil {
		return nil, fmt.Errorf("create claim for appeal: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO claim_request_status_history (claim_request_id, actor_id, to_status, reason, version)
		VALUES ($1::uuid, $2::uuid, 'approved', $3, 1)
	`, claimID, reviewerID, comment); err != nil {
		return nil, fmt.Errorf("record claim for appeal: %w", err)
	}
	if err := members.ClaimPoint(ctx, tx, pointID, newOwnerID, reviewerID, members.EventOwnershipReceived); err != nil {
		return nil, err
	}

	// Other applicants now dispute with the new owner, who has not been asked.
	deadline := newOwnerDeadline()
	rows, err = tx.Query(ctx, `
		UPDATE ownership_appeals SET owner_deadline = $2, owner_response = '', owner_responded_by = NULL,
			owner_responded_at = NULL, version = version + 1, updated_at = now()
		WHERE auto_service_point_id = $1::uuid AND status IN ('sent', 'under_review')
		RETURNING id::text
	`, pointID, deadline)
	if err != nil {
		return nil, fmt.Errorf("reset other appeals: %w", err)
	}
	others, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read other appeals: %w", err)
	}
	for _, appealID := range others {
		if err := s.recordQuestion(ctx, tx, appealID, pointID, deadline); err != nil {
			return nil, err
		}
	}
	return previous, nil
}

func (s *service) adminList(ctx context.Context, status string, limit int) ([]AdminAppeal, int, error) {
	// There is no scheduler yet, so expired documents are deleted when an
	// administrator opens the queue.
	if err := s.purgeExpiredDocuments(ctx); err != nil {
		logging.FromContext(ctx).ErrorContext(ctx, "expired appeal documents were not deleted", "error", err.Error())
	}
	statuses := []string{status}
	if status == "open" {
		statuses = []string{"sent", "under_review"}
	}
	var total int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM ownership_appeals WHERE status = ANY($1)
	`, statuses).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count appeals: %w", err)
	}
	// The history shows phones, because display names are usually empty.
	rows, err := s.pool.Query(ctx, `
		SELECT a.id::text, a.auto_service_point_id::text, COALESCE(NULLIF(s.name_ru, ''), s.name),
			concat_ws(', ', s.city, s.address), a.status, u.phone, a.applicant_position, a.comment,
			owners.phones, a.owner_deadline, a.owner_response, a.owner_responded_at,
			a.status IN ('sent', 'under_review') AND (
				cardinality(owners.phones) = 0 OR a.owner_responded_at IS NOT NULL
				OR COALESCE(a.owner_deadline <= now(), false)
			),
			a.decision_comment, a.decided_at, a.version, a.created_at,
			COALESCE((
				SELECT jsonb_agg(jsonb_build_object('id', d.id, 'name', d.original_filename,
					'content_type', d.content_type, 'size_bytes', d.size_bytes) ORDER BY d.created_at, d.id)
				FROM ownership_appeal_documents d WHERE d.appeal_id = a.id
			), '[]'::jsonb),
			COALESCE((
				SELECT jsonb_agg(jsonb_build_object('event', h.event, 'actor', COALESCE(actor.phone, ''),
					'role', '', 'comment', h.comment, 'created_at', h.created_at) ORDER BY h.id)
				FROM ownership_appeal_history h LEFT JOIN users actor ON actor.id = h.actor_id
				WHERE h.appeal_id = a.id
			), '[]'::jsonb),
			COALESCE((
				SELECT jsonb_agg(jsonb_build_object('event', h.event, 'actor', COALESCE(person.phone, ''),
					'role', h.role, 'comment', '', 'created_at', h.created_at) ORDER BY h.id)
				FROM service_point_access_history h LEFT JOIN users person ON person.id = h.user_id
				WHERE h.auto_service_point_id = a.auto_service_point_id
			), '[]'::jsonb)
		FROM ownership_appeals a
		JOIN auto_service_points s ON s.id = a.auto_service_point_id
		JOIN users u ON u.id = a.applicant_id
		CROSS JOIN LATERAL (
			SELECT COALESCE(array_agg(o.phone ORDER BY m.created_at), '{}') AS phones
			FROM auto_service_point_memberships m JOIN users o ON o.id = m.user_id
			WHERE m.auto_service_point_id = a.auto_service_point_id AND m.role = 'owner' AND m.status = 'active'
		) owners
		WHERE a.status = ANY($1)
		ORDER BY CASE WHEN a.decided_at IS NULL THEN a.created_at END, a.decided_at DESC, a.id
		LIMIT $2
	`, statuses, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("list appeals: %w", err)
	}
	defer rows.Close()
	items := make([]AdminAppeal, 0)
	for rows.Next() {
		var item AdminAppeal
		var documents, history, access []byte
		if err := rows.Scan(
			&item.ID, &item.PointID, &item.PointName, &item.PointAddress, &item.Status, &item.ApplicantPhone,
			&item.Position, &item.Comment, &item.OwnerPhones, &item.OwnerDeadline, &item.OwnerResponse,
			&item.OwnerRespondedAt, &item.CanApprove, &item.DecisionComment, &item.DecidedAt, &item.Version,
			&item.CreatedAt, &documents, &history, &access,
		); err != nil {
			return nil, 0, fmt.Errorf("scan appeal: %w", err)
		}
		if err := errors.Join(
			json.Unmarshal(documents, &item.Documents),
			json.Unmarshal(history, &item.History),
			json.Unmarshal(access, &item.AccessHistory),
		); err != nil {
			return nil, 0, fmt.Errorf("decode appeal details: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate appeals: %w", err)
	}
	return items, total, nil
}

func (s *service) loadDocument(ctx context.Context, appealID, documentID string) (Document, []byte, error) {
	document := Document{ID: documentID}
	var key string
	err := s.pool.QueryRow(ctx, `
		SELECT storage_key, original_filename, content_type, size_bytes
		FROM ownership_appeal_documents WHERE id = $1::uuid AND appeal_id = $2::uuid
	`, documentID, appealID).Scan(&key, &document.Name, &document.ContentType, &document.SizeBytes)
	if errors.Is(err, pgx.ErrNoRows) {
		return Document{}, nil, echo.NewHTTPError(http.StatusNotFound, "Document not found")
	}
	if err != nil {
		return Document{}, nil, fmt.Errorf("find appeal document: %w", err)
	}
	data, err := s.documents.read(key)
	if err != nil {
		return Document{}, nil, fmt.Errorf("read appeal document: %w", err)
	}
	return document, data, nil
}

// purgeExpiredDocuments deletes files some time after the decision. The appeal
// and its history stay. A row is deleted only after its file is gone.
func (s *service) purgeExpiredDocuments(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `
		SELECT d.storage_key FROM ownership_appeal_documents d
		JOIN ownership_appeals a ON a.id = d.appeal_id
		WHERE a.decided_at < $1 ORDER BY a.decided_at LIMIT 100
	`, time.Now().Add(-documentRetention))
	if err != nil {
		return fmt.Errorf("find expired documents: %w", err)
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(keys) == 0 {
		return err
	}
	if err := s.documents.remove(keys); err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM ownership_appeal_documents WHERE storage_key = ANY($1)`, keys); err != nil {
		return fmt.Errorf("delete expired documents: %w", err)
	}
	return nil
}
