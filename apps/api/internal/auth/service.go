package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	otpTTL             = 10 * time.Minute
	otpRequestInterval = 30 * time.Second
	otpHourlyLimit     = 10
)

var (
	errOTPProviderNotConfigured = errors.New("otp provider is not configured")
	errOTPProviderUnavailable   = errors.New("otp provider is unavailable")
	errInvalidVerificationCode  = errors.New("invalid or expired verification code")
	errInvalidRefreshToken      = errors.New("invalid refresh token")
	errUserBlocked              = errors.New("user is blocked")
)

type OTPSender interface {
	SendOTP(ctx context.Context, phone, code string) error
}

type TestOTPSender struct {
	Code string
}

func (s TestOTPSender) SendOTP(context.Context, string, string) error { return nil }

type User struct {
	ID          string   `json:"id"`
	Phone       string   `json:"phone"`
	DisplayName string   `json:"display_name"`
	Roles       []string `json:"roles"`
}

type AuthResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshExpiresIn int    `json:"refresh_expires_in"`
	User             User   `json:"user"`
}

type sessionResult struct {
	response  AuthResponse
	sessionID string
}

type service struct {
	pool     *pgxpool.Pool
	store    *postgresStore
	tokens   *TokenManager
	sender   OTPSender
	testCode string
}

func newService(pool *pgxpool.Pool, tokens *TokenManager, sender OTPSender, testCode string) *service {
	return &service{
		pool: pool, store: newPostgresStore(pool), tokens: tokens, sender: sender, testCode: testCode,
	}
}

func (s *service) requestOTP(ctx context.Context, phone string) (string, error) {
	if s.sender == nil {
		return "", errOTPProviderNotConfigured
	}

	challengeID, createdAt, err := s.store.latestOTPChallenge(ctx, phone)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("find latest otp challenge: %w", err)
	}
	if err == nil && time.Since(createdAt) < otpRequestInterval {
		return challengeID, nil
	}

	recentRequests, err := s.store.countRecentOTPChallenges(ctx, phone)
	if err != nil {
		return "", fmt.Errorf("count otp challenges: %w", err)
	}
	if recentRequests >= otpHourlyLimit {
		return challengeID, nil
	}

	code := s.testCode
	if code == "" {
		value, err := rand.Int(rand.Reader, big.NewInt(1000000))
		if err != nil {
			return "", fmt.Errorf("generate otp: %w", err)
		}
		code = fmt.Sprintf("%06d", value.Int64())
	}
	challengeID, err = s.store.createOTPChallenge(ctx, phone, s.tokens.OTPHash(phone, code), otpTTL)
	if err != nil {
		return "", fmt.Errorf("create otp challenge: %w", err)
	}
	if err := s.sender.SendOTP(ctx, phone, code); err != nil {
		return "", errOTPProviderUnavailable
	}
	return challengeID, nil
}

func (s *service) verifyOTP(ctx context.Context, challengeID, code string) (AuthResponse, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("begin otp verification: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	challenge, err := s.store.loadOTPChallenge(ctx, tx, challengeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthResponse{}, errInvalidVerificationCode
	}
	if err != nil {
		return AuthResponse{}, fmt.Errorf("load otp challenge: %w", err)
	}

	providedHash := s.tokens.OTPHash(challenge.phone, code)
	valid := challenge.consumedAt == nil && time.Now().Before(challenge.expiresAt) && challenge.attempts < challenge.maxAttempts &&
		subtle.ConstantTimeCompare(providedHash, decodeHex(challenge.codeHash)) == 1
	if !valid {
		if challenge.consumedAt == nil && time.Now().Before(challenge.expiresAt) && challenge.attempts < challenge.maxAttempts {
			if err := s.store.incrementOTPAttempts(ctx, tx, challengeID); err != nil {
				return AuthResponse{}, fmt.Errorf("count otp attempt: %w", err)
			}
			if err := tx.Commit(ctx); err != nil {
				return AuthResponse{}, fmt.Errorf("save otp attempt: %w", err)
			}
		}
		return AuthResponse{}, errInvalidVerificationCode
	}

	if err := s.store.consumeOTPChallenge(ctx, tx, challengeID); err != nil {
		return AuthResponse{}, fmt.Errorf("consume otp challenge: %w", err)
	}

	user, status, err := s.store.upsertOTPUser(ctx, tx, challenge.phone)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("upsert otp user: %w", err)
	}
	if status != "active" {
		return AuthResponse{}, errUserBlocked
	}
	if err := s.store.grantClientRole(ctx, tx, user.ID); err != nil {
		return AuthResponse{}, fmt.Errorf("grant client role: %w", err)
	}
	if err := s.store.loadRoles(ctx, tx, &user); err != nil {
		return AuthResponse{}, err
	}

	result, err := s.createSession(ctx, tx, user)
	if err != nil {
		return AuthResponse{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AuthResponse{}, fmt.Errorf("commit otp verification: %w", err)
	}
	return result.response, nil
}

func (s *service) refresh(ctx context.Context, refreshToken string) (AuthResponse, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("begin token refresh: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	session, err := s.store.loadRefreshSession(ctx, tx, RefreshTokenHash(refreshToken))
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthResponse{}, errInvalidRefreshToken
	}
	if err != nil {
		return AuthResponse{}, fmt.Errorf("load refresh session: %w", err)
	}
	if session.status != "active" {
		return AuthResponse{}, errUserBlocked
	}

	user, err := s.store.loadRefreshUser(ctx, tx, session.userID)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("load refresh user: %w", err)
	}
	if err := s.store.loadRoles(ctx, tx, &user); err != nil {
		return AuthResponse{}, err
	}
	result, err := s.createSession(ctx, tx, user)
	if err != nil {
		return AuthResponse{}, err
	}
	if err := s.store.rotateRefreshSession(ctx, tx, session.id, result.sessionID); err != nil {
		return AuthResponse{}, fmt.Errorf("rotate refresh session: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return AuthResponse{}, fmt.Errorf("commit token refresh: %w", err)
	}
	return result.response, nil
}

func (s *service) logout(ctx context.Context, refreshToken string) error {
	if refreshToken != "" && len(refreshToken) <= 256 {
		if err := s.store.revokeRefreshSession(ctx, RefreshTokenHash(refreshToken)); err != nil {
			return fmt.Errorf("revoke refresh session: %w", err)
		}
	}
	return nil
}

func (s *service) me(ctx context.Context, principal *Principal) (User, error) {
	user, err := s.store.loadCurrentUser(ctx, principal.UserID)
	if err != nil {
		return User{}, fmt.Errorf("load current user: %w", err)
	}
	user.Roles = principal.Roles
	return user, nil
}

func (s *service) createSession(ctx context.Context, tx pgx.Tx, user User) (sessionResult, error) {
	refreshToken, refreshHash, err := NewRefreshToken()
	if err != nil {
		return sessionResult{}, err
	}
	sessionID, err := s.store.createAuthSession(ctx, tx, user.ID, refreshHash, RefreshTokenTTL)
	if err != nil {
		return sessionResult{}, fmt.Errorf("create auth session: %w", err)
	}
	accessToken, err := s.tokens.Issue(user.ID, sessionID, user.Roles)
	if err != nil {
		return sessionResult{}, err
	}
	return sessionResult{
		sessionID: sessionID,
		response: AuthResponse{
			AccessToken: accessToken, RefreshToken: refreshToken,
			ExpiresIn: int(AccessTokenTTL.Seconds()), RefreshExpiresIn: int(RefreshTokenTTL.Seconds()),
			User: user,
		},
	}, nil
}

func decodeHex(value string) []byte {
	result := make([]byte, len(value)/2)
	for index := range result {
		var current byte
		_, _ = fmt.Sscanf(value[index*2:index*2+2], "%02X", &current)
		result[index] = current
	}
	return result
}
