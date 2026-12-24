package serviceprofile

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

func (h *Handler) ListPoints(c echo.Context) error {
	principal := auth.PrincipalFromContext(c)
	items, err := h.service().ListPoints(c.Request().Context(), principal.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) GetPoint(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	principal := auth.PrincipalFromContext(c)
	point, err := h.service().GetPoint(c.Request().Context(), principal.UserID, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, point)
}

func (h *Handler) UpdatePoint(c echo.Context) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	var input updatePointInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.normalize(); err != nil {
		return err
	}
	resolvedHours, err := resolveOpeningHoursPatch(input.OpeningHours, input.OpeningHoursRules)
	if err != nil {
		return err
	}
	expectedUpdatedAt, err := parseExpectedUpdatedAt(input.UpdatedAt)
	if err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	point, err := h.service().UpdatePoint(
		c.Request().Context(), principal.UserID, pointID, input, resolvedHours, expectedUpdatedAt,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, point)
}

func (h *Handler) AdminUpdatePoint(c echo.Context) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	var input adminUpdatePointInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.normalize(); err != nil {
		return err
	}
	resolvedHours, err := resolveOpeningHoursPatch(input.OpeningHours, input.OpeningHoursRules)
	if err != nil {
		return err
	}
	expectedUpdatedAt, err := parseExpectedUpdatedAt(input.UpdatedAt)
	if err != nil {
		return err
	}

	point, err := h.service().AdminUpdatePoint(
		c.Request().Context(), pointID, input, resolvedHours, expectedUpdatedAt,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, point)
}
