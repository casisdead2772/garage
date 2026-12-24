package claims

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/logging"
	"pasat/apps/api/internal/members"
	"pasat/apps/api/internal/messaging"
)

const (
	claimCodeTTL      = 10 * time.Minute
	claimCodeInterval = 30 * time.Second
	claimSearchLimit  = 10
	minPhoneDigits    = 6
)

// claimCodeLimits protect the owner of the number from unwanted messages and
// the card from guessing: every code allows only a few attempts.
var claimCodeLimits = []struct {
	column string
	max    int
	window time.Duration
}{
	{"auto_service_point_id", 10, time.Hour},
	{"auto_service_point_id", 20, 24 * time.Hour},
	{"phone", 5, time.Hour},
	{"user_id", 5, time.Hour},
	{"ip_hash", 20, time.Hour},
}

var (
	errPointNotFound     = echo.NewHTTPError(http.StatusNotFound, "Auto service point not found")
	errPointOwned        = echo.NewHTTPError(http.StatusConflict, "Auto service point already has an owner")
	errWrongCode         = echo.NewHTTPError(http.StatusBadRequest, "Invalid or expired verification code")
	errCodeExhausted     = echo.NewHTTPError(http.StatusTooManyRequests, "Too many wrong attempts; request a new code")
	errTooManyCodes      = echo.NewHTTPError(http.StatusTooManyRequests, "Too many codes requested; try again later")
	errSenderUnavailable = echo.NewHTTPError(http.StatusServiceUnavailable, "Phone verification is not available")
)

// Options configure claims by a code sent to a number of the card.
type Options struct {
	Environment string
	// Secret keys the hashes of codes and IP addresses.
	Secret string
	// TestCode replaces random codes. Ignored in production.
	TestCode string
	// Sender may be nil: then phone claims are refused.
	Sender messaging.Sender
}

func (s *service) phoneClaimsAvailable() bool {
	return s.options.Sender != nil
}

func (s *service) searchClaimable(ctx context.Context, userID, query string) ([]ClaimablePoint, error) {
	if digits, ok := phoneDigits(query); ok {
		return s.store.searchClaimableByPhone(ctx, userID, digits, claimSearchLimit)
	}
	return s.store.searchClaimableByText(ctx, userID, query, claimSearchLimit)
}

func (s *service) getClaimable(ctx context.Context, userID, pointID string) (ClaimablePoint, error) {
	item, err := s.store.getClaimable(ctx, userID, pointID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ClaimablePoint{}, errPointNotFound
	}
	return item, err
}

func (s *service) sendClaimCode(ctx context.Context, pointID, phoneID, userID, ip string) (codeSent, error) {
	if !s.phoneClaimsAvailable() {
		return codeSent{}, errSenderUnavailable
	}
	code, err := s.newClaimCode()
	if err != nil {
		return codeSent{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return codeSent{}, fmt.Errorf("begin claim code: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := s.store.lockClaimPoint(ctx, tx, pointID); errors.Is(err, pgx.ErrNoRows) {
		return codeSent{}, errPointNotFound
	} else if err != nil {
		return codeSent{}, fmt.Errorf("lock point for claim code: %w", err)
	}
	owned, err := s.pointOwned(ctx, tx, pointID)
	if err != nil {
		return codeSent{}, err
	}
	if owned {
		return codeSent{}, errPointOwned
	}
	phone, name, err := s.store.loadClaimPhone(ctx, tx, pointID, phoneID)
	if errors.Is(err, pgx.ErrNoRows) {
		return codeSent{}, echo.NewHTTPError(http.StatusNotFound, "Phone not found on this card")
	}
	if err != nil {
		return codeSent{}, fmt.Errorf("load claim phone: %w", err)
	}

	ipHash := s.hash("claim-ip", clientNetwork(ip))
	if err := s.enforceCodeLimits(ctx, tx, pointID, phone, userID, ipHash); err != nil {
		return codeSent{}, err
	}
	challengeID, err := s.store.createClaimCode(ctx, tx, claimCode{
		pointID: pointID, userID: userID, phone: phone, ipHash: ipHash,
		codeHash: s.codeHash(pointID, userID, phone, code),
	}, claimCodeTTL)
	if err != nil {
		return codeSent{}, fmt.Errorf("create claim code: %w", err)
	}
	// Committed before sending: a slow channel must not hold locks, and a
	// failed attempt still counts towards the limits.
	if err := tx.Commit(ctx); err != nil {
		return codeSent{}, fmt.Errorf("commit claim code: %w", err)
	}

	err = s.options.Sender.Send(ctx, messaging.Message{
		To:      phone,
		Text:    fmt.Sprintf("Garage: код %s для управления карточкой «%s». Если это не вы, никому его не сообщайте.", code, name),
		Purpose: messaging.PurposeClaimCode,
	})
	if err != nil {
		logging.FromContext(ctx).ErrorContext(ctx, "claim code was not sent", "error", err.Error())
		return codeSent{}, errSenderUnavailable
	}

	sent := codeSent{
		ChallengeID: challengeID,
		ExpiresIn:   int(claimCodeTTL.Seconds()),
		ResendIn:    int(claimCodeInterval.Seconds()),
	}
	if s.options.Environment == "development" {
		sent.TestCode = s.options.TestCode
	}
	return sent, nil
}

func (s *service) enforceCodeLimits(ctx context.Context, tx pgx.Tx, pointID, phone, userID string, ipHash []byte) error {
	// The point is locked already. The other counters are shared between cards.
	keys := []string{"phone:" + phone, "user:" + userID, fmt.Sprintf("ip:%x", ipHash)}
	sort.Strings(keys)
	for _, key := range keys {
		if err := s.store.lockCounter(ctx, tx, "claim-code:"+key); err != nil {
			return fmt.Errorf("lock claim code counter: %w", err)
		}
	}

	values := map[string]any{"auto_service_point_id": pointID, "phone": phone, "user_id": userID, "ip_hash": ipHash}
	for _, limit := range claimCodeLimits {
		count, err := s.store.countClaimCodes(ctx, tx, limit.column, values[limit.column], limit.window)
		if err != nil {
			return fmt.Errorf("count claim codes: %w", err)
		}
		if count >= limit.max {
			return errTooManyCodes
		}
	}
	recent, err := s.store.hasRecentClaimCode(ctx, tx, pointID, userID, claimCodeInterval)
	if err != nil {
		return fmt.Errorf("check recent claim code: %w", err)
	}
	if recent {
		return echo.NewHTTPError(http.StatusTooManyRequests, "A code was just sent; wait before requesting another")
	}
	return nil
}

func (s *service) claimByCode(ctx context.Context, pointID, challengeID, userID, code string) (Claim, error) {
	if !s.phoneClaimsAvailable() {
		return Claim{}, errSenderUnavailable
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Claim{}, fmt.Errorf("begin phone claim: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// The point is locked first, as when a code is sent, so that parallel
	// claims of one card wait for each other here.
	if _, err := s.store.lockClaimPoint(ctx, tx, pointID); errors.Is(err, pgx.ErrNoRows) {
		return Claim{}, errPointNotFound
	} else if err != nil {
		return Claim{}, fmt.Errorf("lock point for phone claim: %w", err)
	}

	stored, err := s.store.lockClaimCode(ctx, tx, challengeID, pointID, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Claim{}, errWrongCode
	}
	if err != nil {
		return Claim{}, fmt.Errorf("load claim code: %w", err)
	}
	if stored.attempts >= stored.maxAttempts {
		return Claim{}, errCodeExhausted
	}
	if !hmac.Equal(stored.codeHash, s.codeHash(pointID, userID, stored.phone, code)) {
		if err := s.store.countClaimCodeAttempt(ctx, tx, challengeID); err != nil {
			return Claim{}, fmt.Errorf("count claim code attempt: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return Claim{}, fmt.Errorf("save claim code attempt: %w", err)
		}
		if stored.attempts+1 >= stored.maxAttempts {
			return Claim{}, errCodeExhausted
		}
		return Claim{}, errWrongCode
	}

	owned, err := s.pointOwned(ctx, tx, pointID)
	if err != nil {
		return Claim{}, err
	}
	if owned {
		return Claim{}, errPointOwned
	}
	if err := s.store.consumeClaimCode(ctx, tx, challengeID); err != nil {
		return Claim{}, fmt.Errorf("consume claim code: %w", err)
	}
	claimID, err := s.store.insertPhoneClaim(ctx, tx, pointID, userID)
	if isUniqueViolation(err) {
		return Claim{}, errPointOwned
	}
	if err != nil {
		return Claim{}, fmt.Errorf("create phone claim: %w", err)
	}
	if err := s.store.insertHistory(ctx, tx, claimID, userID, nil, "approved", "", 1); err != nil {
		return Claim{}, err
	}
	if err := members.ClaimPoint(ctx, tx, pointID, userID, userID, members.EventClaimedByPhone); err != nil {
		return Claim{}, err
	}
	claim, err := s.store.loadClaim(ctx, tx, claimID)
	if err != nil {
		return Claim{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Claim{}, fmt.Errorf("commit phone claim: %w", err)
	}
	return claim, nil
}

// pointOwned must run after the point is locked.
func (s *service) pointOwned(ctx context.Context, tx pgx.Tx, pointID string) (bool, error) {
	claimed, err := s.store.pointClaimed(ctx, tx, pointID)
	if err != nil {
		return false, fmt.Errorf("check claimed point: %w", err)
	}
	if claimed {
		return true, nil
	}
	return members.HasOwner(ctx, tx, pointID)
}

func (s *service) newClaimCode() (string, error) {
	if s.options.TestCode != "" && s.options.Environment != "production" {
		return s.options.TestCode, nil
	}
	value, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate claim code: %w", err)
	}
	return fmt.Sprintf("%06d", value.Int64()), nil
}

func (s *service) codeHash(pointID, userID, phone, code string) []byte {
	return s.hash("claim-code", strings.ToLower(pointID), strings.ToLower(userID), phone, code)
}

func (s *service) hash(parts ...string) []byte {
	mac := hmac.New(sha256.New, []byte(s.options.Secret))
	_, _ = mac.Write([]byte(strings.Join(parts, "\x00")))
	return mac.Sum(nil)
}

// clientNetwork is the unit of the IP limit: one IPv6 customer has a whole /64.
func clientNetwork(ip string) string {
	address, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	address = address.Unmap().WithZone("")
	if address.Is6() {
		if prefix, err := address.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return address.String()
}

// phoneDigits recognises a query that looks like a phone number. Short numbers
// are not searched, otherwise hidden digits could be guessed one by one.
func phoneDigits(query string) (string, bool) {
	var digits strings.Builder
	for _, char := range query {
		switch {
		case char >= '0' && char <= '9':
			digits.WriteRune(char)
		case strings.ContainsRune(" +-().", char):
		default:
			return "", false
		}
	}
	value := strings.TrimPrefix(digits.String(), "00")
	return value, len(value) >= minPhoneDigits
}

// maskPhone keeps the country code and the last two digits: +48 •• ••• •• 03.
func maskPhone(phone string) string {
	if len(phone) < 6 {
		return "••••"
	}
	hidden := len(phone) - 5
	if hidden == 7 {
		return phone[:3] + " •• ••• •• " + phone[len(phone)-2:]
	}
	return phone[:3] + " " + strings.Repeat("•", hidden) + " " + phone[len(phone)-2:]
}
