package claims

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Lower case without Polish accents, so that "lodz" finds "Łódź".
const plainText = `translate(lower(%s), 'ąćęłńóśźżё', 'acelnoszzе')`

const claimableSelection = `
	SELECT s.id::text, COALESCE(NULLIF(s.name_ru, ''), s.name), s.category,
		COALESCE(s.address, ''), s.city,
		COALESCE((
			SELECT jsonb_agg(jsonb_build_object('id', p.id, 'phone', p.phone, 'label', p.label)
				ORDER BY p.is_primary DESC, p.created_at, p.phone)
			FROM service_point_phones p WHERE p.auto_service_point_id = s.id
		), '[]'::jsonb),
		CASE
			WHEN EXISTS (
				SELECT 1 FROM auto_service_point_memberships m
				WHERE m.auto_service_point_id = s.id AND m.user_id = $1::uuid AND m.status = 'active'
			) THEN 'yours'
			WHEN s.claim_status = 'claimed' OR EXISTS (
				SELECT 1 FROM auto_service_point_memberships m
				WHERE m.auto_service_point_id = s.id AND m.role = 'owner' AND m.status = 'active'
			) THEN 'owned'
			ELSE 'free'
		END
	FROM auto_service_points s
	WHERE s.is_active
`

func (s *store) searchClaimableByText(ctx context.Context, userID, query string, limit int) ([]ClaimablePoint, error) {
	name := fmt.Sprintf(plainText, "concat_ws(' ', s.name, s.name_ru, s.brand)")
	everything := fmt.Sprintf(plainText, "concat_ws(' ', s.name, s.name_ru, s.brand, s.address, s.city)")
	escape := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

	sql := claimableSelection
	args := []any{userID}
	words := strings.Fields(query)
	if len(words) > 8 {
		words = words[:8]
	}
	for _, word := range words {
		args = append(args, "%"+escape.Replace(word)+"%")
		sql += fmt.Sprintf(" AND %s LIKE %s", everything, fmt.Sprintf(plainText, fmt.Sprintf("$%d::text", len(args))))
	}
	args = append(args, escape.Replace(strings.Join(words, " ")), limit)
	phrase := fmt.Sprintf(plainText, fmt.Sprintf("$%d::text", len(args)-1))
	sql += fmt.Sprintf(`
		ORDER BY CASE WHEN %[1]s LIKE %[2]s || '%%' THEN 0 WHEN %[1]s LIKE '%%' || %[2]s || '%%' THEN 1 ELSE 2 END,
			s.name, s.id
		LIMIT $%[3]d`, name, phrase, len(args))
	return s.queryClaimable(ctx, sql, args...)
}

func (s *store) searchClaimableByPhone(ctx context.Context, userID, digits string, limit int) ([]ClaimablePoint, error) {
	return s.queryClaimable(ctx, claimableSelection+`
		AND EXISTS (
			SELECT 1 FROM service_point_phones p
			WHERE p.auto_service_point_id = s.id AND p.phone LIKE '%' || $2::text
		)
		ORDER BY s.name, s.id LIMIT $3
	`, userID, digits, limit)
}

func (s *store) getClaimable(ctx context.Context, userID, pointID string) (ClaimablePoint, error) {
	return scanClaimable(s.pool.QueryRow(ctx, claimableSelection+` AND s.id = $2::uuid`, userID, pointID))
}

func (s *store) queryClaimable(ctx context.Context, sql string, args ...any) ([]ClaimablePoint, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("search claimable points: %w", err)
	}
	defer rows.Close()
	items := make([]ClaimablePoint, 0)
	for rows.Next() {
		item, err := scanClaimable(rows)
		if err != nil {
			return nil, fmt.Errorf("scan claimable point: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate claimable points: %w", err)
	}
	return items, nil
}

func scanClaimable(row pgx.Row) (ClaimablePoint, error) {
	var item ClaimablePoint
	var phonesJSON []byte
	if err := row.Scan(
		&item.ID, &item.Name, &item.Category, &item.Address, &item.City, &phonesJSON, &item.Ownership,
	); err != nil {
		return item, err
	}
	var phones []struct{ ID, Phone, Label string }
	if err := json.Unmarshal(phonesJSON, &phones); err != nil {
		return item, fmt.Errorf("decode claimable phones: %w", err)
	}
	item.Phones = make([]ClaimablePhone, 0, len(phones))
	for _, phone := range phones {
		item.Phones = append(item.Phones, ClaimablePhone{ID: phone.ID, Masked: maskPhone(phone.Phone), Label: phone.Label})
	}
	return item, nil
}

func (s *store) pointClaimed(ctx context.Context, tx pgx.Tx, pointID string) (bool, error) {
	var claimed bool
	err := tx.QueryRow(ctx, `
		SELECT claim_status = 'claimed' FROM auto_service_points WHERE id = $1::uuid
	`, pointID).Scan(&claimed)
	return claimed, err
}

func (s *store) loadClaimPhone(ctx context.Context, tx pgx.Tx, pointID, phoneID string) (phone, name string, err error) {
	err = tx.QueryRow(ctx, `
		SELECT p.phone, COALESCE(NULLIF(s.name_ru, ''), s.name)
		FROM service_point_phones p JOIN auto_service_points s ON s.id = p.auto_service_point_id
		WHERE p.id = $1::uuid AND p.auto_service_point_id = $2::uuid
	`, phoneID, pointID).Scan(&phone, &name)
	return phone, name, err
}

func (s *store) lockCounter(ctx context.Context, tx pgx.Tx, key string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key)
	return err
}

// countClaimCodes takes the column name only from claimCodeLimits.
func (s *store) countClaimCodes(ctx context.Context, tx pgx.Tx, column string, value any, window time.Duration) (int, error) {
	var count int
	err := tx.QueryRow(ctx, fmt.Sprintf(`
		SELECT count(*) FROM service_point_claim_codes
		WHERE %s = $1 AND created_at > now() - $2::interval
	`, column), value, window).Scan(&count)
	return count, err
}

func (s *store) hasRecentClaimCode(ctx context.Context, tx pgx.Tx, pointID, userID string, interval time.Duration) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM service_point_claim_codes
			WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid AND created_at > now() - $3::interval
		)
	`, pointID, userID, interval).Scan(&exists)
	return exists, err
}

type claimCode struct {
	pointID     string
	userID      string
	phone       string
	ipHash      []byte
	codeHash    []byte
	attempts    int
	maxAttempts int
}

// createClaimCode also cancels earlier codes: only the last one is valid.
func (s *store) createClaimCode(ctx context.Context, tx pgx.Tx, code claimCode, ttl time.Duration) (string, error) {
	if _, err := tx.Exec(ctx, `
		UPDATE service_point_claim_codes SET consumed_at = now()
		WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid AND consumed_at IS NULL
	`, code.pointID, code.userID); err != nil {
		return "", err
	}
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO service_point_claim_codes (auto_service_point_id, user_id, phone, ip_hash, code_hash, expires_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, now() + $6::interval) RETURNING id::text
	`, code.pointID, code.userID, code.phone, code.ipHash, code.codeHash, ttl).Scan(&id)
	return id, err
}

// lockClaimCode finds a usable code. The number must still belong to the card.
func (s *store) lockClaimCode(ctx context.Context, tx pgx.Tx, id, pointID, userID string) (claimCode, error) {
	var code claimCode
	err := tx.QueryRow(ctx, `
		SELECT c.phone, c.code_hash, c.attempts, c.max_attempts
		FROM service_point_claim_codes c
		WHERE c.id = $1::uuid AND c.auto_service_point_id = $2::uuid AND c.user_id = $3::uuid
			AND c.consumed_at IS NULL AND c.expires_at > now()
			AND EXISTS (
				SELECT 1 FROM service_point_phones p
				WHERE p.auto_service_point_id = c.auto_service_point_id AND p.phone = c.phone
			)
		FOR UPDATE OF c
	`, id, pointID, userID).Scan(&code.phone, &code.codeHash, &code.attempts, &code.maxAttempts)
	return code, err
}

func (s *store) countClaimCodeAttempt(ctx context.Context, tx pgx.Tx, id string) error {
	_, err := tx.Exec(ctx, `UPDATE service_point_claim_codes SET attempts = attempts + 1 WHERE id = $1::uuid`, id)
	return err
}

func (s *store) consumeClaimCode(ctx context.Context, tx pgx.Tx, id string) error {
	_, err := tx.Exec(ctx, `UPDATE service_point_claim_codes SET consumed_at = now() WHERE id = $1::uuid`, id)
	return err
}

func (s *store) insertPhoneClaim(ctx context.Context, tx pgx.Tx, pointID, userID string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO claim_requests (auto_service_point_id, requester_id, verification_method, status, decided_at)
		VALUES ($1::uuid, $2::uuid, 'phone_code', 'approved', now()) RETURNING id::text
	`, pointID, userID).Scan(&id)
	return id, err
}
