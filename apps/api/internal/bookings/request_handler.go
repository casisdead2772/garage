package bookings

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/request"
)

func (h *Handler) CreateRequest(c echo.Context) error {
	var input createRequestInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.normalize(); err != nil {
		return asHTTPError(err)
	}

	item, err := h.service.CreateRequest(c.Request().Context(), input)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *Handler) ListRequests(c echo.Context) error {
	pointID := strings.TrimSpace(c.QueryParam("point_id"))
	if pointID != "" && !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "point_id must be a UUID")
	}
	items, err := h.service.ListRequests(c.Request().Context(), pointID)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) ConfirmRequest(c echo.Context) error {
	id := strings.TrimSpace(c.Param("id"))
	if !uuidPattern.MatchString(id) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	var input confirmRequestInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if (input.StartsAt == nil) != (input.EndsAt == nil) {
		return echo.NewHTTPError(http.StatusBadRequest, "starts_at and ends_at must be provided together")
	}

	confirmed, err := h.service.ConfirmRequest(c.Request().Context(), id, input)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, confirmed)
}

func (h *Handler) RejectRequest(c echo.Context) error {
	return h.decideRequest(c, "rejected")
}

func (h *Handler) CancelRequest(c echo.Context) error {
	return h.decideRequest(c, "cancelled")
}

func (h *Handler) decideRequest(c echo.Context, targetStatus string) error {
	id := strings.TrimSpace(c.Param("id"))
	if !uuidPattern.MatchString(id) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	var input requestDecisionInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	comment, err := normalizeDecisionComment(input.DecisionComment)
	if err != nil {
		return asHTTPError(err)
	}

	updated, err := h.service.DecideRequest(c.Request().Context(), id, targetStatus, comment)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, updated)
}

func (h *Handler) ProposeRequestTime(c echo.Context) error {
	id := strings.TrimSpace(c.Param("id"))
	if !uuidPattern.MatchString(id) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	var input proposeRequestTimeInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := validateFutureInterval(input.StartsAt, input.EndsAt); err != nil {
		return asHTTPError(err)
	}
	comment, err := normalizeDecisionComment(input.DecisionComment)
	if err != nil {
		return asHTTPError(err)
	}

	updated, err := h.service.ProposeRequestTime(c.Request().Context(), id, input.StartsAt, input.EndsAt, comment)
	if err != nil {
		return asHTTPError(err)
	}
	return c.JSON(http.StatusOK, updated)
}
