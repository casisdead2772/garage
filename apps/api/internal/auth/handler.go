package auth

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/request"
)

var phonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Handler struct {
	service *service
}

func NewHandler(pool *pgxpool.Pool, tokens *TokenManager, sender OTPSender, testCode string) *Handler {
	return &Handler{service: newService(pool, tokens, sender, testCode)}
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.POST("/api/v1/auth/otp/request", h.RequestOTP)
	e.POST("/api/v1/auth/otp/verify", h.VerifyOTP)
	e.POST("/api/v1/auth/refresh", h.Refresh)
	e.POST("/api/v1/auth/logout", h.Logout)
	e.GET("/api/v1/auth/me", h.Me, requireAuth)
}

func (h *Handler) RequestOTP(c echo.Context) error {
	var input struct {
		Phone string `json:"phone"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	input.Phone = strings.TrimSpace(input.Phone)
	if !phonePattern.MatchString(input.Phone) {
		return echo.NewHTTPError(http.StatusBadRequest, "Phone must use international E.164 format")
	}

	challengeID, err := h.service.requestOTP(c.Request().Context(), input.Phone)
	if errors.Is(err, errOTPProviderNotConfigured) {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "OTP provider is not configured")
	}
	if errors.Is(err, errOTPProviderUnavailable) {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "OTP provider is temporarily unavailable")
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusAccepted, h.otpAccepted(challengeID))
}

func (h *Handler) otpAccepted(challengeID string) map[string]string {
	response := map[string]string{"status": "accepted", "challenge_id": challengeID}
	if h.service.testCode != "" {
		response["test_code"] = h.service.testCode
	}
	return response
}

func (h *Handler) VerifyOTP(c echo.Context) error {
	var input struct {
		ChallengeID string `json:"challenge_id"`
		Code        string `json:"code"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if !uuidPattern.MatchString(input.ChallengeID) || len(input.Code) != 6 {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid verification request")
	}

	response, err := h.service.verifyOTP(c.Request().Context(), input.ChallengeID, input.Code)
	if errors.Is(err, errInvalidVerificationCode) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid or expired verification code")
	}
	if errors.Is(err, errUserBlocked) {
		return echo.NewHTTPError(http.StatusForbidden, "User is blocked")
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response)
}

func (h *Handler) Refresh(c echo.Context) error {
	var input struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if len(input.RefreshToken) < 32 || len(input.RefreshToken) > 256 {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid refresh token")
	}

	response, err := h.service.refresh(c.Request().Context(), input.RefreshToken)
	if errors.Is(err, errInvalidRefreshToken) {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid refresh token")
	}
	if errors.Is(err, errUserBlocked) {
		return echo.NewHTTPError(http.StatusForbidden, "User is blocked")
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response)
}

func (h *Handler) Logout(c echo.Context) error {
	var input struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := h.service.logout(c.Request().Context(), input.RefreshToken); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) Me(c echo.Context) error {
	user, err := h.service.me(c.Request().Context(), PrincipalFromContext(c))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, user)
}
