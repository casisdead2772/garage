package auth

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"
)

// Every created challenge counts, used or not. With five attempts per code the
// phone limits also bound guessing: at most 75 guesses a day for one number.
const (
	otpRequestInterval = 30 * time.Second
	otpPhoneHourLimit  = 5
	otpPhoneDayLimit   = 15
	// Several people may share one address, for example in a mobile network.
	otpIPHourLimit = 30
	otpIPDayLimit  = 150
)

// otpLimitError tells the caller when the next code can be requested.
type otpLimitError struct {
	retryAfter time.Duration
}

func (e *otpLimitError) Error() string { return "too many verification code requests" }

type otpUsage struct {
	lastHour, lastDay int
	// hourFreeAt and dayFreeAt are when the oldest request leaves the window.
	hourFreeAt, dayFreeAt *time.Time
	latestAt              *time.Time
	now                   time.Time
}

// lockOTPRequests serializes requests for one phone and one network until the
// end of the transaction. Without it parallel requests all see the same count.
// The order is always phone, then network, so two requests cannot deadlock.
func (s *postgresStore) lockOTPRequests(ctx context.Context, tx pgx.Tx, phone string, network netip.Addr) error {
	for _, key := range []string{"otp-phone:" + phone, "otp-network:" + network.String()} {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key); err != nil {
			return fmt.Errorf("lock otp requests: %w", err)
		}
	}
	return nil
}

func (s *postgresStore) otpUsage(ctx context.Context, tx pgx.Tx, column string, value any) (otpUsage, error) {
	var usage otpUsage
	err := tx.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE created_at > clock_timestamp() - interval '1 hour'), count(*),
			min(created_at) FILTER (WHERE created_at > clock_timestamp() - interval '1 hour') + interval '1 hour',
			min(created_at) + interval '1 day', max(created_at), clock_timestamp()
		FROM auth_otp_challenges
		WHERE `+column+` = $1 AND created_at > clock_timestamp() - interval '1 day'
	`, value).Scan(&usage.lastHour, &usage.lastDay, &usage.hourFreeAt, &usage.dayFreeAt, &usage.latestAt, &usage.now)
	if err != nil {
		return otpUsage{}, fmt.Errorf("count otp requests by %s: %w", column, err)
	}
	return usage, nil
}

func (u otpUsage) check(hourLimit, dayLimit int) error {
	switch {
	case u.lastDay >= dayLimit:
		return &otpLimitError{retryAfter: u.dayFreeAt.Sub(u.now)}
	case u.lastHour >= hourLimit:
		return &otpLimitError{retryAfter: u.hourFreeAt.Sub(u.now)}
	default:
		return nil
	}
}

func (u otpUsage) checkInterval() error {
	if u.latestAt == nil {
		return nil
	}
	if wait := otpRequestInterval - u.now.Sub(*u.latestAt); wait > 0 {
		return &otpLimitError{retryAfter: wait}
	}
	return nil
}

// forgetOldNetworks keeps addresses only as long as the longest window. Rows
// taken by a parallel request are skipped.
func (s *postgresStore) forgetOldNetworks(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		UPDATE auth_otp_challenges SET request_ip = NULL
		WHERE id IN (
			SELECT id FROM auth_otp_challenges
			WHERE request_ip IS NOT NULL AND created_at < now() - interval '1 day'
			ORDER BY created_at LIMIT 100
			FOR UPDATE SKIP LOCKED
		)
	`)
	if err != nil {
		return fmt.Errorf("forget old otp networks: %w", err)
	}
	return nil
}
