package claims

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

const (
	minSearchLength = 2
	maxSearchLength = 200
)

// ClaimablePhone never contains the full number: the person chooses where the
// code goes, but cannot type or read the destination here.
type ClaimablePhone struct {
	ID     string `json:"id"`
	Masked string `json:"masked"`
	Label  string `json:"label"`
}

// ClaimablePoint is a card as shown to someone who is looking for their service.
type ClaimablePoint struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Category string           `json:"category"`
	Address  string           `json:"address"`
	City     string           `json:"city"`
	Phones   []ClaimablePhone `json:"phones"`
	// Ownership is "free", "owned" by someone else or "yours".
	Ownership string `json:"ownership"`
}

type codeSent struct {
	ChallengeID string `json:"challenge_id"`
	ExpiresIn   int    `json:"expires_in"`
	ResendIn    int    `json:"resend_in"`
	// TestCode is set only in development, like in the sign-in response.
	TestCode string `json:"test_code,omitempty"`
}

func (h *Handler) SearchClaimable(c echo.Context) error {
	query := strings.TrimSpace(c.QueryParam("q"))
	if length := len([]rune(query)); length < minSearchLength || length > maxSearchLength {
		return echo.NewHTTPError(http.StatusBadRequest, "Search text must contain between 2 and 200 characters")
	}
	items, err := h.service.searchClaimable(c.Request().Context(), auth.PrincipalFromContext(c).UserID, query)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		"items": items, "phone_claims_available": h.service.phoneClaimsAvailable(),
	})
}

func (h *Handler) GetClaimable(c echo.Context) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	item, err := h.service.getClaimable(c.Request().Context(), auth.PrincipalFromContext(c).UserID, pointID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		"item": item, "phone_claims_available": h.service.phoneClaimsAvailable(),
	})
}

func (h *Handler) SendClaimCode(c echo.Context) error {
	pointID := c.Param("id")
	var input struct {
		PhoneID string `json:"phone_id"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if !uuidPattern.MatchString(pointID) || !uuidPattern.MatchString(input.PhoneID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point or phone id")
	}
	sent, err := h.service.sendClaimCode(
		c.Request().Context(), pointID, input.PhoneID, auth.PrincipalFromContext(c).UserID, c.RealIP(),
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusAccepted, sent)
}

func (h *Handler) VerifyClaimCode(c echo.Context) error {
	pointID := c.Param("id")
	var input struct {
		ChallengeID string `json:"challenge_id"`
		Code        string `json:"code"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if !uuidPattern.MatchString(pointID) || !uuidPattern.MatchString(input.ChallengeID) || len(input.Code) != 6 {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid verification request")
	}
	claim, err := h.service.claimByCode(
		c.Request().Context(), pointID, input.ChallengeID, auth.PrincipalFromContext(c).UserID, input.Code,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, claim)
}
