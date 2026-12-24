package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 30 * 24 * time.Hour
)

var ErrInvalidToken = errors.New("invalid token")

type Principal struct {
	UserID    string
	SessionID string
	Roles     []string
}

func (p Principal) HasRole(role string) bool {
	for _, value := range p.Roles {
		if value == role {
			return true
		}
	}
	return false
}

type TokenManager struct {
	secret []byte
	now    func() time.Time
}

type accessClaims struct {
	Subject   string   `json:"sub"`
	SessionID string   `json:"sid"`
	Roles     []string `json:"roles"`
	Type      string   `json:"type"`
	IssuedAt  int64    `json:"iat"`
	ExpiresAt int64    `json:"exp"`
}

func NewTokenManager(secret string) *TokenManager {
	return &TokenManager{secret: []byte(secret), now: time.Now}
}

func (m *TokenManager) Issue(userID, sessionID string, roles []string) (string, error) {
	now := m.now()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, err := json.Marshal(accessClaims{
		Subject: userID, SessionID: sessionID, Roles: roles, Type: "access",
		IssuedAt: now.Unix(), ExpiresAt: now.Add(AccessTokenTTL).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("marshal access token: %w", err)
	}
	unsigned := header + "." + base64.RawURLEncoding.EncodeToString(payload)
	signature := m.sign(unsigned)
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func (m *TokenManager) Parse(token string) (Principal, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Principal{}, ErrInvalidToken
	}
	unsigned := parts[0] + "." + parts[1]
	provided, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || subtle.ConstantTimeCompare(provided, m.sign(unsigned)) != 1 {
		return Principal{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Principal{}, ErrInvalidToken
	}
	var claims accessClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Principal{}, ErrInvalidToken
	}
	if claims.Type != "access" || claims.Subject == "" || claims.SessionID == "" || claims.ExpiresAt <= m.now().Unix() {
		return Principal{}, ErrInvalidToken
	}
	return Principal{UserID: claims.Subject, SessionID: claims.SessionID, Roles: claims.Roles}, nil
}

func (m *TokenManager) sign(value string) []byte {
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(value))
	return mac.Sum(nil)
}

func (m *TokenManager) OTPHash(phone, code string) []byte {
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte("otp\x00" + phone + "\x00" + code))
	return mac.Sum(nil)
}

func NewRefreshToken() (string, []byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("generate refresh token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	return token, hash[:], nil
}

func RefreshTokenHash(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
