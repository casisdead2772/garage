package auth

import (
	"context"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresStore struct {
	pool *pgxpool.Pool
}

type otpChallenge struct {
	phone       string
	codeHash    string
	expiresAt   time.Time
	consumedAt  *time.Time
	attempts    int
	maxAttempts int
}

type refreshSession struct {
	id     string
	userID string
	status string
}

func newPostgresStore(pool *pgxpool.Pool) *postgresStore {
	return &postgresStore{pool: pool}
}

// latestUsableOTPChallenge finds a code sent within the interval that can still be entered.
func (s *postgresStore) latestUsableOTPChallenge(ctx context.Context, tx pgx.Tx, phone string, interval time.Duration) (string, error) {
	var challengeID string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM auth_otp_challenges
		WHERE phone = $1 AND consumed_at IS NULL AND expires_at > now() AND attempts < max_attempts
			AND created_at > clock_timestamp() - $2::interval
		ORDER BY created_at DESC LIMIT 1
	`, phone, interval).Scan(&challengeID)
	return challengeID, err
}

// createOTPChallenge uses the clock, not the start of the transaction: the
// transaction may have waited for the lock.
func (s *postgresStore) createOTPChallenge(ctx context.Context, tx pgx.Tx, phone string, codeHash []byte, network netip.Addr, ttl time.Duration) (string, error) {
	var challengeID string
	err := tx.QueryRow(ctx, `
		INSERT INTO auth_otp_challenges (phone, code_hash, request_ip, created_at, expires_at)
		SELECT $1, $2, $3, moment, moment + $4::interval FROM clock_timestamp() AS moment
		RETURNING id::text
	`, phone, codeHash, network, ttl).Scan(&challengeID)
	return challengeID, err
}

func (s *postgresStore) discardOTPChallenge(ctx context.Context, challengeID string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE auth_otp_challenges SET consumed_at = now() WHERE id = $1::uuid
	`, challengeID)
	return err
}

func (s *postgresStore) loadOTPChallenge(ctx context.Context, tx pgx.Tx, challengeID string) (otpChallenge, error) {
	var challenge otpChallenge
	err := tx.QueryRow(ctx, `
		SELECT phone, encode(code_hash, 'hex'), expires_at, consumed_at, attempts, max_attempts
		FROM auth_otp_challenges WHERE id = $1::uuid FOR UPDATE
	`, challengeID).Scan(
		&challenge.phone, &challenge.codeHash, &challenge.expiresAt, &challenge.consumedAt,
		&challenge.attempts, &challenge.maxAttempts,
	)
	return challenge, err
}

func (s *postgresStore) incrementOTPAttempts(ctx context.Context, tx pgx.Tx, challengeID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE auth_otp_challenges SET attempts = attempts + 1 WHERE id = $1::uuid
	`, challengeID)
	return err
}

func (s *postgresStore) consumeOTPChallenge(ctx context.Context, tx pgx.Tx, challengeID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE auth_otp_challenges SET consumed_at = now() WHERE id = $1::uuid
	`, challengeID)
	return err
}

func (s *postgresStore) upsertOTPUser(ctx context.Context, tx pgx.Tx, phone string) (User, string, error) {
	var user User
	var status string
	err := tx.QueryRow(ctx, `
		INSERT INTO users (phone) VALUES ($1)
		ON CONFLICT (phone) DO UPDATE SET updated_at = now()
		RETURNING id::text, phone, display_name, status
	`, phone).Scan(&user.ID, &user.Phone, &user.DisplayName, &status)
	return user, status, err
}

func (s *postgresStore) grantClientRole(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role) VALUES ($1::uuid, 'client')
		ON CONFLICT DO NOTHING
	`, userID)
	return err
}

func (s *postgresStore) loadRoles(ctx context.Context, tx pgx.Tx, user *User) error {
	return tx.QueryRow(ctx, `
		SELECT COALESCE(array_agg(role), '{}') FROM user_roles WHERE user_id = $1::uuid
	`, user.ID).Scan(&user.Roles)
}

func (s *postgresStore) loadRefreshSession(ctx context.Context, tx pgx.Tx, refreshTokenHash []byte) (refreshSession, error) {
	var session refreshSession
	err := tx.QueryRow(ctx, `
		SELECT s.id::text, s.user_id::text, u.status
		FROM auth_sessions s JOIN users u ON u.id = s.user_id
		WHERE s.refresh_token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > now()
		FOR UPDATE OF s
	`, refreshTokenHash).Scan(&session.id, &session.userID, &session.status)
	return session, err
}

func (s *postgresStore) loadRefreshUser(ctx context.Context, tx pgx.Tx, userID string) (User, error) {
	user := User{ID: userID}
	err := tx.QueryRow(ctx, `
		SELECT phone, display_name FROM users WHERE id = $1::uuid
	`, userID).Scan(&user.Phone, &user.DisplayName)
	return user, err
}

func (s *postgresStore) createAuthSession(ctx context.Context, tx pgx.Tx, userID string, refreshTokenHash []byte, ttl time.Duration) (string, error) {
	var sessionID string
	err := tx.QueryRow(ctx, `
		INSERT INTO auth_sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1::uuid, $2, now() + $3::interval) RETURNING id::text
	`, userID, refreshTokenHash, ttl).Scan(&sessionID)
	return sessionID, err
}

func (s *postgresStore) rotateRefreshSession(ctx context.Context, tx pgx.Tx, oldSessionID, newSessionID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE auth_sessions SET revoked_at = now(), replaced_by_session_id = $2::uuid
		WHERE id = $1::uuid
	`, oldSessionID, newSessionID)
	return err
}

func (s *postgresStore) revokeRefreshSession(ctx context.Context, refreshTokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE auth_sessions SET revoked_at = now()
		WHERE refresh_token_hash = $1 AND revoked_at IS NULL
	`, refreshTokenHash)
	return err
}

func (s *postgresStore) loadCurrentUser(ctx context.Context, userID string) (User, error) {
	var user User
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, phone, display_name FROM users WHERE id = $1::uuid
	`, userID).Scan(&user.ID, &user.Phone, &user.DisplayName)
	return user, err
}
